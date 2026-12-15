"use client";

import Image from "next/image";
import { useEffect, useState, type FormEvent } from "react";
import styles from "./login.module.css";
import { safeReturnPath } from "../../lib/portal-routes";

const photos = ["/snsu-building.jpg", "/bsn-building.png", "/snsu-office.jpg"];

export default function LoginPage() {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [slide, setSlide] = useState(0);

  useEffect(() => {
    const timer = window.setTimeout(() => setSlide((current) => (current + 1) % photos.length), 5000);
    return () => window.clearTimeout(timer);
  }, [slide]);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setError("");
    try {
      const response = await fetch("/api/auth/login", {
        method: "POST", headers: { "Content-Type": "application/json" },
        credentials: "same-origin", body: JSON.stringify({ username: username.trim(), password }),
      });
      if (!response.ok) {
        const body = await response.json().catch(() => null);
        throw new Error(body?.error ?? (response.status === 401 ? "Username atau kata sandi tidak cocok." : "Tidak dapat masuk. Coba lagi."));
      }
      window.location.replace(safeReturnPath(new URLSearchParams(window.location.search).get("next")) || "/");
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Tidak dapat masuk. Coba lagi.");
      setBusy(false);
    }
  }

  return <main className={styles.shell}>
    <header className={styles.masthead}>
      <div className={styles.brand}><Image src="/snsu-si-logo.png" alt="Logo SI Satuan Internasional" width={60} height={60} priority /><div><strong>SATU SNSU</strong><span>Data dan Kinerja</span></div></div>
      <div className={styles.unit}><span>Aplikasi data dan kinerja</span><strong>DIREKTORAT SNSU</strong></div>
    </header>
    <div className={styles.content}>
      <aside className={styles.visual} aria-label="Foto lingkungan SNSU">
        {photos.map((photo, index) => <Image key={photo} src={photo} alt="" fill sizes="(max-width: 920px) 100vw, 56vw" priority={index === 0} loading={index === 0 ? undefined : "eager"} className={`${styles.photo} ${slide === index ? styles.active : ""}`} />)}
        <div className={styles.visualOverlay}><div className={styles.dots} aria-label="Pilih foto">{photos.map((photo, index) => <button key={photo} type="button" aria-label={`Tampilkan foto ${index + 1}`} aria-current={slide === index ? "true" : undefined} className={slide === index ? styles.current : ""} onClick={() => setSlide(index)} />)}</div></div>
      </aside>
      <section className={styles.formPanel}>
        <span className={styles.eyebrow}>AKSES DATA DAN KINERJA</span>
        <h1>Selamat datang</h1>
        <p>Masukkan username dan kata sandi untuk membuka dasbor SNSU.</p>
        <form onSubmit={submit}>
          <h2>Masuk</h2>
          <label htmlFor="username">Username</label>
          <input id="username" name="username" autoComplete="username" placeholder="Username" value={username} onChange={event => setUsername(event.target.value)} required />
          <label htmlFor="password">Kata sandi</label>
          <div className={styles.passwordField}><input id="password" name="password" type={showPassword ? "text" : "password"} autoComplete="current-password" placeholder="Kata sandi" value={password} onChange={event => setPassword(event.target.value)} required /><button type="button" onClick={() => setShowPassword(!showPassword)} aria-label={showPassword ? "Sembunyikan kata sandi" : "Tampilkan kata sandi"}>{showPassword ? "Sembunyikan" : "Lihat"}</button></div>
          {error ? <p className={styles.error} role="alert">{error}</p> : null}
          <button className={styles.submit} disabled={busy} type="submit">{busy ? "Memeriksa akun…" : "Masuk"}</button>
        </form>
      </section>
    </div>
  </main>;
}
