import { useEffect, useState } from "react";
import { decide, getDecisions, setConsent } from "./api";
import History from "./History";
import type { DecideRequest, DecideResponse, DecisionRecord } from "./types";

export default function App() {
  const [form, setForm] = useState<DecideRequest>({
    user_id: "u1",
    region: "EU",
    data_category: "email",
    purpose: "advertising",
  });
  const [result, setResult] = useState<DecideResponse | null>(null);
  const [error, setError] = useState<string | null>(null);

  const [history, setHistory] = useState<DecisionRecord[]>([]);

  async function refreshHistory() {
    try {
      setHistory(await getDecisions(form.user_id));
    } catch (e) {
      setError(e instanceof Error ? e.message : "Could not load history");
    }
  }

  useEffect(() => {
    refreshHistory();
  }, []);

  function update(field: keyof DecideRequest, value: string) {
    setForm({ ...form, [field]: value });
  }

  async function submit() {
    setError(null);
    try {
      setResult(await decide(form));
      await refreshHistory();
    } catch (e) {
      setResult(null);
      setError(e instanceof Error ? e.message : "Something went wrong");
    }
  }

  async function changeConsent(granted: boolean) {
    setError(null);
    try {
      await setConsent({ user_id: form.user_id, purpose: form.purpose, granted });
      await submit(); //rerun the decision so result reflects change
    } catch (e) {
      setError(e instanceof Error ? e.message: "Could not update consent");
    }
  }

  return (
    <main style={{ maxWidth: 640, margin: "2rem auto", fontFamily: "sans-serif" }}>
      <h1>consentd</h1>

      {(Object.keys(form) as (keyof DecideRequest)[]).map((field) => (
        <label key={field} style={{ display: "block", marginBottom: 8 }}>
          {field}
          <input
            style={{ display: "block", width: "100%" }}
            value={form[field]}
            onChange={(e) => update(field, e.target.value)}
          />
        </label>
      ))}
      <button onClick={submit}>Decide</button>

      <button onClick={() => changeConsent(true)} style={{ marginLeft: 8 }}>
        Grant Consent 
      </button>
      <button onClick={() => changeConsent(false)} style={{ marginLeft: 8}}>
        Revoke Consent 
      </button>

      {error && <p style={{ color: "crimson" }}>{error}</p>}

      {result && (
        <section>
          <h2>{result.allowed ? "✅ Allowed" : "⛔ Not allowed"}</h2>
          <p>{result.reason}</p>
          <ol>
            {result.trace.map((step, i) => (
              <li key={i} style={{ fontWeight: step.matched ? "bold" : "normal" }}>
                {step.rule_id ?? "(consent check)"}: {step.note}
              </li>
            ))}
          </ol>
        </section>
      )}

      <h2>History for {form.user_id}</h2>
      <History records={history} />

    </main>
  );
}