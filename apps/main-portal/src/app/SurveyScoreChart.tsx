"use client";

import { useState } from "react";
import styles from "./survey-score.module.css";

export type QuestionScore = { question: string; counts: number[]; valid: number; missing: number; invalid: number; mean: number | null };
const colors = ["#c86a3b", "#b77916", "#4f86a6", "#056992"];
const number = (value: number, digits = 0) => value.toLocaleString("id-ID", { maximumFractionDigits: digits });
const score = (value: number) => value.toLocaleString("id-ID", { minimumFractionDigits: 2, maximumFractionDigits: 2 });
const excludedAnswers = (item: QuestionScore) => [item.missing > 0 ? `${number(item.missing)} kosong` : "", item.invalid > 0 ? `${number(item.invalid)} di luar skala` : ""].filter(Boolean).join(" · ");

export default function SurveyScoreChart({ scores, onPoint }: { scores: QuestionScore[]; onPoint?: (question: string) => void }) {
  const [lowestFirst, setLowestFirst] = useState(false);
  const ordered = lowestFirst ? [...scores].sort((a, b) => (a.mean ?? Infinity) - (b.mean ?? Infinity) || Number(a.question.slice(1)) - Number(b.question.slice(1))) : scores;
  const valid = scores.filter(item => item.mean !== null && item.valid > 0);
  const lowest = valid.length ? Math.min(...valid.map(item => item.mean!)) : null;
  const lowestQuestions = valid.filter(item => item.mean === lowest).map(item => item.question);
  const excluded = scores.reduce((sum, item) => sum + item.missing + item.invalid, 0);
  return <div className={styles.chart}>
    <div className={styles.intro}><p>Skala <strong>1–4</strong> · semakin tinggi, semakin baik.</p><label data-chart-controls>Urutan<select aria-label="Urutan pertanyaan survei" value={lowestFirst ? "score" : "question"} onChange={event => setLowestFirst(event.target.value === "score")}><option value="question">Kode pertanyaan</option><option value="score">Skor terendah dulu</option></select></label></div>
    {lowest !== null && <p className={styles.lowest}>Terendah: <strong>{lowestQuestions.join(", ")} · {score(lowest)} / 4</strong></p>}
    <div className={styles.header} aria-hidden="true"><span>Kode</span><div className={styles.axis}><span>Rata-rata</span><div>{[0, 1, 2, 3, 4].map(tick => <span key={tick}>{tick}</span>)}</div></div><span>Skor</span><span>Valid</span></div>
    <ol className={styles.rows}>{ordered.map(item => <li key={item.question} data-question={item.question}>
      <div className={styles.question}>{onPoint ? <button type="button" onClick={() => onPoint(item.question)} aria-label={`Lihat jawaban ${item.question}`}>{item.question}</button> : <strong>{item.question}</strong>}</div>
      <div className={styles.track} role="img" aria-label={`${item.question}, rata-rata ${item.mean === null ? "belum tersedia" : score(item.mean)} dari 4; ${number(item.valid)} jawaban valid${excludedAnswers(item) ? "; " + excludedAnswers(item) : ""}`}>{item.mean !== null && <span style={{ width: (item.mean / 4 * 100) + "%" }} />}</div>
      <strong className={styles.mean}>{item.mean === null ? "—" : score(item.mean)}</strong>
      <span className={styles.valid}>{number(item.valid)}{excludedAnswers(item) && <abbr title={excludedAnswers(item)} aria-label={excludedAnswers(item)}>*</abbr>}</span>
    </li>)}</ol>
    <p className={styles.note}>{excluded > 0 ? `* ${number(excluded)} jawaban kosong / di luar skala tidak masuk rata-rata.` : "Rata-rata hanya memakai jawaban 1–4."}</p>
    <details className={styles.distributions} data-chart-controls>
      <summary>Lihat sebaran jawaban 1–4</summary>
      <div className={styles.legend} aria-label="Nilai jawaban">{colors.map((color, index) => <span key={color}><i style={{ background: color }} />Nilai {index + 1}</span>)}</div>
      <ol className={styles.distributionRows}>{ordered.map(item => <li key={item.question}>
        <strong>{item.question}</strong>
        <div className={styles.distribution}>{item.valid > 0 ? <div className={styles.stack}>{item.counts.map((count, index) => count > 0 && <span key={index} className={styles.segment} style={{ width: (count / item.valid * 100) + "%", background: colors[index] }} tabIndex={0} role="img" aria-label={`${item.question}, nilai ${index + 1}: ${number(count)} jawaban (${number(count / item.valid * 100, 1)} persen)`}>{count / item.valid >= .08 && <span>{index + 1} · {number(count / item.valid * 100)}%</span>}<span className={styles.tooltip} role="tooltip">Nilai {index + 1}: {number(count)} ({number(count / item.valid * 100, 1)}%)</span></span>)}</div> : <span className={styles.unavailable}>Tidak ada jawaban valid</span>}
          {excludedAnswers(item) && <small>{excludedAnswers(item)}</small>}
        </div>
      </li>)}</ol>
    </details>
  </div>;
}
