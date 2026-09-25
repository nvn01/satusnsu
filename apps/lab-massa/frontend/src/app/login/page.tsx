"use client";

import Image from "next/image";
import { useState, type FormEvent } from "react";
import styles from "./login.module.css";

export default function LoginPage() {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setError("");
    try {
      const response = await fetch("/api/auth/login", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        credentials: "same-origin",
        body: JSON.stringify({ username: username.trim(), password }),
      });
      if (!response.ok) {
        const body = await response.json().catch(() => null);
        throw new Error(body?.error ?? "Akun atau kata sandi tidak cocok.");
      }
      window.location.replace("/");
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Tidak dapat masuk. Coba lagi.");
      setBusy(false);
    }
  }

  return <main className={styles.shell}>
    <section className={styles.left}>
      <div className={styles.brand}><Image src="/snsu-si-logo.png" alt="Logo SI" width={40} height={40} priority /><strong>SATU SNSU</strong></div>
      <div className={styles.formArea}>
        <div className={styles.identity}><Image src="/snsu-si-logo.png" alt="Satuan Internasional" width={72} height={72} /><span>DATA &amp; KINERJA</span></div>
        <h1>Masuk ke Laboratorium SNSU Massa</h1>
        <p className={styles.description}>Lihat data dan kegiatan Laboratorium SNSU Massa dalam satu tempat.</p>
        <form onSubmit={submit}>
          <label htmlFor="username">Nomor pegawai</label>
          <input id="username" name="username" autoComplete="username" inputMode="numeric" placeholder="Masukkan nomor pegawai" value={username} onChange={(event) => setUsername(event.target.value)} required />
          <label htmlFor="password">Kata sandi</label>
          <div className={styles.passwordField}><input id="password" name="password" type={showPassword ? "text" : "password"} autoComplete="current-password" placeholder="Masukkan kata sandi" value={password} onChange={(event) => setPassword(event.target.value)} required /><button type="button" onClick={() => setShowPassword(!showPassword)} aria-label={showPassword ? "Sembunyikan kata sandi" : "Tampilkan kata sandi"}>{showPassword ? "Sembunyikan" : "Lihat"}</button></div>
          {error ? <p className={styles.error} role="alert">{error}</p> : null}
          <button className={styles.submit} disabled={busy} type="submit">{busy ? "Memeriksa akun…" : "Masuk"}</button>
        </form>
      </div>
      <p className={styles.footer}>Portal internal Laboratorium SNSU Massa</p>
    </section>
    <aside className={styles.visual}><Image src="/metrology-login.png" alt="Kegiatan di laboratorium metrologi" fill sizes="(max-width: 850px) 100vw, 48vw" priority /><div className={styles.caption}><span>SATU SNSU</span><strong>Data Laboratorium Massa yang mudah ditinjau.</strong><p>Laboratorium SNSU Massa</p></div></aside>
  </main>;
}
