import { useEffect, useState } from "react";
import { api, errorMessage } from "../api";
import { Alert } from "../components/ui";
import type { StarGiftBatchHistoryRow } from "../types";

export function StarGiftBatchHistory() {
  const [rows, setRows] = useState<StarGiftBatchHistoryRow[]>([]);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  async function load() {
    setBusy(true); setError("");
    try { setRows((await api.starGiftBatchHistory()).rows ?? []); }
    catch (err) { setError(errorMessage(err)); }
    finally { setBusy(false); }
  }
  useEffect(() => { void load(); }, []);
  return (
    <section style={{ marginTop: 28, padding: 20, border: "1px solid var(--g-color-line-generic)", borderRadius: 12 }}>
      <header style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 12 }}>
        <div><h2 style={{ margin: 0 }}>Gift batch history</h2><p>Recent admin batches and recipient outcomes.</p></div>
        <button type="button" onClick={() => void load()} disabled={busy}>Refresh</button>
      </header>
      {error && <Alert>{error}</Alert>}
      {rows.length === 0 && !busy && !error && <p>No gift batches recorded yet.</p>}
      <div style={{ overflowX: "auto", marginTop: 14 }}>
        <table style={{ width: "100%", borderCollapse: "collapse", textAlign: "left" }}>
          <thead><tr><th>Batch</th><th>Gift</th><th>Operator</th><th>Status</th><th>Recipients</th><th>Sold out</th><th>Created</th></tr></thead>
          <tbody>{rows.map((row) => <tr key={row.batch_id}>
            <td><code>{row.batch_id}</code><details><summary>Recipients</summary><ul>{row.items.map((item) => <li key={item.recipient_user_id}>{item.recipient_user_id}: {item.status}{item.gift_instance_id ? " · gift #" + item.gift_instance_id : ""}{item.error_code ? " (" + item.error_code + ")" : ""}</li>)}</ul></details></td>
            <td>{row.gift_id}</td><td>{row.creator}</td><td>{row.status}</td>
            <td>{row.succeeded_count}/{row.recipient_count} succeeded · {row.failed_count} failed</td><td>{row.sold_out_count}</td>
            <td>{new Date(row.created_at).toLocaleString()}</td>
          </tr>)}</tbody>
        </table>
      </div>
    </section>
  );
}