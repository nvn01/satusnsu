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
        method: "POST", headers: { "Content-Type": "application/json" },
        credentials: "same-origin", body: JSON.stringify({ username: username.trim(), password }),
      });
      if (!response.ok) {
        const body = await response.json().catch(() => null);
        throw new Error(body?.error ?? "Username atau kata sandi tidak cocok.");
      }
      window.location.replace("/");
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Tidak dapat masuk. Coba lagi.");
      setBusy(false);
    }
  }

  return <main className={styles.shell}>
    <header className={styles.masthead}>
      <div className={styles.brand}><Image src="/snsu-si-logo.png" alt="Logo SI Satuan Internasional" width={60} height={60} priority /><div><strong>SATU SNSU</strong><span>Laboratorium SNSU Massa</span></div></div>
      <div className={styles.unit}><span>Aplikasi data laboratorium</span><strong>SNSU MASSA</strong></div>
    </header>
    <div className={styles.content}>
      <aside className={styles.visual} aria-label="Ilustrasi analis Laboratorium SNSU Massa">
        <Image src="/lab-massa-analyst-v2.png" alt="Analis laki-laki Laboratorium SNSU Massa dengan anak timbangan dan neraca presisi" fill sizes="(max-width: 920px) 100vw, 56vw" priority className={styles.illustration} />
      </aside>
      <section className={styles.formPanel}>
        <span className={styles.eyebrow}>AKSES LABORATORIUM MASSA</span>
        <h1>Selamat datang</h1>
        <p>Masukkan username dan kata sandi untuk membuka dasbor laboratorium.</p>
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
