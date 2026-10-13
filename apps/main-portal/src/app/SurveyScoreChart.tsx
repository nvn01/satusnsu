"use client";

import { useState } from "react";
import styles from "./survey-score.module.css";

export type QuestionScore = { question: string; counts: number[]; valid: number; missing: number; invalid: number; mean: number | null };
const colors = ["#c86a3b", "#b77916", "#4f86a6", "#056992"];
const number = (value: number, digits = 0) => value.toLocaleString("id-ID", { maximumFractionDigits: digits });

export default function SurveyScoreChart({ scores, onPoint }: { scores: QuestionScore[]; onPoint?: (question: string) => void }) {
  const [lowestFirst, setLowestFirst] = useState(false);
  const ordered = lowestFirst ? [...scores].sort((a, b) => (a.mean ?? Infinity) - (b.mean ?? Infinity) || Number(a.question.slice(1)) - Number(b.question.slice(1))) : scores;
  const valid = scores.filter(item => item.mean !== null && item.valid > 0);
  const lowest = valid.length ? Math.min(...valid.map(item => item.mean!)) : null;
  const lowestQuestions = valid.filter(item => item.mean === lowest).map(item => item.question);
  const excluded = scores.reduce((sum, item) => sum + item.missing + item.invalid, 0);
  return <div className={styles.chart}>
    <div className={styles.intro}><p>Skala <strong>1–4</strong> · semakin tinggi, semakin baik.</p><label data-chart-controls>Urutan<select aria-label="Urutan pertanyaan survei" value={lowestFirst ? "score" : "question"} onChange={event => setLowestFirst(event.target.value === "score")}><option value="question">Kode pertanyaan</option><option value="score">Skor terendah dulu</option></select></label></div>
    {lowest !== null && <p className={styles.lowest}>Skor terendah pada pilihan ini: <strong>{lowestQuestions.join(", ")} · {number(lowest, 2)} / 4</strong></p>}
    <div className={styles.legend} aria-label="Nilai jawaban">{colors.map((color, index) => <span key={color}><i style={{ background: color }} />Nilai {index + 1}</span>)}<span>Sebaran dari jawaban valid</span></div>
    <div className={styles.header} aria-hidden="true"><span>Pertanyaan</span><span>Rata-rata · skala 1–4</span><span>Sebaran jawaban 1–4</span><span>Valid</span></div>
    <ol className={styles.rows}>{ordered.map(item => <li key={item.question} data-question={item.question}>
      <div className={styles.question}>{onPoint ? <button type="button" onClick={() => onPoint(item.question)} aria-label={`Lihat jawaban ${item.question}`}>{item.question}</button> : <strong>{item.question}</strong>}</div>
      <div className={styles.mean}><strong>{item.mean === null ? "Belum ada skor" : number(item.mean, 2) + " / 4"}</strong><div className={styles.track} role="img" aria-label={`${item.question}, rata-rata ${item.mean === null ? "belum tersedia" : number(item.mean, 2)} pada skala 1 sampai 4`}><span className={styles.ticks} aria-hidden="true">{[1, 2, 3, 4].map(tick => <i key={tick} />)}</span>{item.mean !== null && <i className={styles.marker} style={{ left: ((item.mean - 1) / 3 * 100) + "%" }} />}</div><span className={styles.endpoints} aria-hidden="true"><span>1</span><span>4</span></span></div>
      <div className={styles.distribution}>{item.valid > 0 ? <div className={styles.stack}>{item.counts.map((count, index) => count > 0 && <span key={index} className={styles.segment} style={{ width: (count / item.valid * 100) + "%", background: colors[index] }} tabIndex={0} role="img" aria-label={`${item.question}, nilai ${index + 1}: ${number(count)} jawaban (${number(count / item.valid * 100, 1)} persen)`}>{count / item.valid >= .08 && <span>{index + 1} · {number(count / item.valid * 100)}%</span>}<span className={styles.tooltip} role="tooltip">Nilai {index + 1}: {number(count)} ({number(count / item.valid * 100, 1)}%)</span></span>)}</div> : <span className={styles.unavailable}>Tidak ada jawaban valid</span>}
        {(item.missing > 0 || item.invalid > 0) && <small>{item.missing > 0 ? number(item.missing) + " kosong" : ""}{item.missing > 0 && item.invalid > 0 ? " · " : ""}{item.invalid > 0 ? number(item.invalid) + " di luar skala" : ""}</small>}
      </div><div className={styles.valid}><strong>{number(item.valid)}</strong><span>jawaban valid</span></div>
    </li>)}</ol>
    <p className={styles.note}>Rata-rata dihitung per pertanyaan dan pola isian. {excluded > 0 ? number(excluded) + " jawaban kosong / di luar skala tidak masuk rata-rata." : "Jawaban kosong tidak menjadi nol."} Pilih pertanyaan pada rincian untuk melihat jawaban pembentuknya.</p>
  </div>;
}
