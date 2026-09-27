#!/usr/bin/env python3
"""Staging HTTP regression using short lived synthetic database sessions.

Run on Debian with the existing staging Compose stack. No application server is
started by this script. The synthetic user and sessions are removed on exit.
"""

import hashlib
import json
import secrets
import subprocess
import urllib.error
import urllib.request
import uuid


DB_CONTAINER = "satusnsu-staging-postgres-1"
PORTAL = "http://100.100.20.3:3100"
MASSA = "http://100.100.20.3:3120"
CUTOFF = "2026-07-08"
EXPECTED = {
    "pelaksana": 458,
    "penyelia": 329,
    "target-selesai": 134,
    "target-terima": 112,
    "revisi": 8,
    "billing": 408,
}


def sql(query):
    result = subprocess.run(
        ["docker", "exec", "-i", DB_CONTAINER, "sh", "-c",
         'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -v ON_ERROR_STOP=1 -At'],
        input=query, text=True, capture_output=True, check=True,
    )
    return result.stdout.strip()


def request(base, path, cookie=None, method="GET"):
    headers = {"Cookie": cookie} if cookie else {}
    req = urllib.request.Request(base + path, headers=headers, method=method)
    opener = urllib.request.build_opener(urllib.request.HTTPHandler())
    try:
        with opener.open(req, timeout=15) as response:
            return response.status, dict(response.headers), response.read()
    except urllib.error.HTTPError as error:
        return error.code, dict(error.headers), error.read()


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


def checked(base, path, cookie, status=200):
    code, headers, body = request(base, path, cookie)
    assert code == status, f"{path}: HTTP {code}, expected {status}"
    return json.loads(body) if status == 200 and body else None


def login_redirect(base, cookie):
    req = urllib.request.Request(base + "/login", headers={"Cookie": cookie})
    opener = urllib.request.build_opener(NoRedirect)
    try:
        opener.open(req, timeout=15)
        raise AssertionError("active session did not redirect /login")
    except urllib.error.HTTPError as error:
        assert error.code in (307, 308), f"/login returned {error.code}"
        assert error.headers.get("Location", "").endswith("/"), "wrong login redirect"


def main():
    user_id = str(uuid.uuid4())
    username = "staging_regression_" + uuid.uuid4().hex[:16]
    portal_token = secrets.token_urlsafe(32)
    massa_token = secrets.token_urlsafe(32)
    assert len(portal_token) == len(massa_token) == 43
    portal_cookie = "satusnsu_main_session=" + portal_token
    massa_cookie = "satusnsu_massa_session=" + massa_token
    try:
        sql(f"""
            INSERT INTO users (id, username, display_name, account_status)
            VALUES ('{user_id}', '{username}', 'Staging regression', 'ACTIVE');
            INSERT INTO access_grants (user_id, application_id, role_id)
            SELECT '{user_id}', id, (SELECT id FROM roles ORDER BY code LIMIT 1)
            FROM applications WHERE code IN ('main-portal', 'lab-massa');
            INSERT INTO refresh_sessions (user_id, application_id, token_hash, expires_at)
            VALUES
              ('{user_id}', (SELECT id FROM applications WHERE code='main-portal'),
               '{hashlib.sha256(portal_token.encode()).hexdigest()}', now()+interval '10 minutes'),
              ('{user_id}', (SELECT id FROM applications WHERE code='lab-massa'),
               '{hashlib.sha256(massa_token.encode()).hexdigest()}', now()+interval '10 minutes');
        """)
        login_redirect(PORTAL, portal_cookie)
        login_redirect(MASSA, massa_cookie)
        assert checked(PORTAL, "/api/auth/me", portal_cookie)["username"] == username
        assert checked(MASSA, "/api/auth/me", massa_cookie)["username"] == username
        checked(MASSA, "/api/auth/me", "satusnsu_massa_session=" + portal_token, 401)
        checked(PORTAL, "/api/auth/me", "satusnsu_main_session=" + massa_token, 401)

        summary = checked(MASSA, f"/api/sparta/summary?division=pr&through={CUTOFF}", massa_cookie)
        assert summary["division"] == "massa" and summary["total"] == 329
        allowed_orders = set(sql("""
            SELECT f.order_number FROM sparta_certificate_facts f
            WHERE f.source_division='massa' AND f.order_number IS NOT NULL
              AND (SELECT count(*) FROM sparta_certificate_facts c
                   WHERE c.order_number=f.order_number)=1;
        """).splitlines())
        page = 1
        checked_rows = 0
        while True:
            batch = checked(MASSA, f"/api/sparta/records?sheet=Daftar%20Pelaksana&page={page}", massa_cookie)
            for row in batch["records"]:
                order = row["fields"].get("No. Order")
                assert str(order) in allowed_orders, (
                    f"Lab Massa exposed an ambiguous or foreign order; allowed={len(allowed_orders)}, "
                    f"field_type={type(order).__name__}"
                )
                checked_rows += 1
            if checked_rows == batch["total"]:
                break
            assert batch["records"], "Lab Massa pagination stopped early"
            page += 1
        assert checked_rows == 664, f"Lab Massa source rows changed: {checked_rows}"

        filters = f"field=massa&through={CUTOFF}"
        charts = checked(PORTAL, "/api/analytics/service-activity?" + filters, portal_cookie)
        actual = {chart["kind"]: chart["count"] for chart in charts["charts"]}
        assert actual == EXPECTED, f"chart counts changed: {actual}"
        for chart in charts["charts"]:
            kind = chart["kind"]
            for quarter, expected in enumerate([chart["count"], *chart["quarterly"]]):
                result = checked(PORTAL,
                    f"/api/analytics/service-activity/records?{filters}&kind={kind}&quarter={quarter}&page=1",
                    portal_cookie)
                assert result["total"] == expected, f"{kind} quarter {quarter}: chart/drill-down mismatch"
                assert result["source"]["sha256"] == charts["source"]["sha256"]
                assert all(row["field"] == "massa" and row["eventDate"] <= CUTOFF and
                           row["authorized"] <= CUTOFF and row["sourceRow"] > 0
                           for row in result["records"]), f"{kind}: invalid drill-down row"
            assert sum(chart["quarterly"]) == chart["count"]
        checked(PORTAL, "/api/analytics/service-activity?field=massa&through=invalid", portal_cookie, 400)

        code, _, _ = request(PORTAL, "/api/auth/logout", portal_cookie, "POST")
        assert code == 200
        checked(PORTAL, "/api/auth/me", portal_cookie, 401)
        code, _, _ = request(MASSA, "/api/auth/logout", massa_cookie, "POST")
        assert code == 200
        checked(MASSA, "/api/auth/me", massa_cookie, 401)
        print(f"PASS staging auth, lab boundary ({checked_rows} rows), six chart/drill-down filters")
    finally:
        sql(f"DELETE FROM users WHERE id='{user_id}';")


if __name__ == "__main__":
    main()
