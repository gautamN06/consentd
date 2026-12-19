import type { DecisionRecord } from "./types";

export default function History({ records }: { records: DecisionRecord[] }) {
  if (records.length === 0) return <p>No decisions yet for this user.</p>;

  return (
    <ul>
      {records.map((r) => (
        <li key={r.id} style={{ marginBottom: 8 }}>
          {r.allowed ? "✅" : "⛔"} {r.request.purpose} / {r.request.data_category} /{" "}
          {r.request.region} — {new Date(r.decided_at).toLocaleString()}
          <details>
            <summary>{r.reason}</summary>
            <ol>
              {r.trace.map((step, i) => (
                <li key={i} style={{ fontWeight: step.matched ? "bold" : "normal" }}>
                  {step.rule_id ?? "(consent check)"}: {step.note}
                </li>
              ))}
            </ol>
          </details>
        </li>
      ))}
    </ul>
  );
}

