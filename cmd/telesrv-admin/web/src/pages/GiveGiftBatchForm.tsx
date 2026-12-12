import { CheckCircle2, CircleAlert, Gift, Loader2 } from "../components/icons";
import { useMemo, useState } from "react";
import { api, errorMessage } from "../api";
import { Alert, JsonBlock } from "../components/ui";
import type { StarGiftBatchResult, StarGiftCatalogRow } from "../types";

export function GiveGiftBatchForm({ gift, onDone }: { gift: StarGiftCatalogRow; onDone?: () => void }) {
  const [rawIDs, setRawIDs] = useState("");
  const [message, setMessage] = useState("");
  const [reason, setReason] = useState("");
  const [hideName, setHideName] = useState(false);
  const [result, setResult] = useState<StarGiftBatchResult | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [executionCommandID, setExecutionCommandID] = useState("");

  const ids = useMemo(() => rawIDs.split(/[\s,;]+/).map((value) => value.trim()).filter(Boolean), [rawIDs]);
  const uniqueIDs = new Set(ids);
  const inputError = ids.length > 50
    ? "Maximum 50 recipients per batch"
    : ids.some((id) => !/^[1-9][0-9]*$/.test(id))
      ? "Enter positive numeric user IDs, separated by commas or new lines"
      : uniqueIDs.size !== ids.length
        ? "Duplicate user IDs are not allowed"
        : "";

  const canConfirm = result?.status === "dry_run" && result.failed_count === 0;
  const armed = canConfirm && !inputError && reason.trim().length > 0;

  function invalidate() {
    setResult(null);
    setError("");
    setExecutionCommandID("");
  }

  async function run(confirm: boolean) {
    if (ids.length === 0 || inputError) {
      setError(inputError || "Add at least one user ID");
      return;
    }
    if (!reason.trim()) {
      setError("Enter an operation reason for the audit log");
      return;
    }
    const commandID = confirm ? (executionCommandID || `gift-batch-${crypto.randomUUID()}`) : "";
    if (confirm && !executionCommandID) setExecutionCommandID(commandID);
    setBusy(true);
    setError("");
    try {
      const data = await api.giveStarGiftBatch({
        command_id: commandID,
        recipient_user_ids: ids,
        gift_id: gift.GiftID,
        hide_name: hideName,
        message: message.trim(),
        reason: reason.trim(),
        confirm
      });
      setResult(data);
      if (confirm && data.failed_count === 0) {
        setExecutionCommandID("");
        onDone?.();
      }
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="give-form">
      <header className="give-hero">
        <div className="give-hero-art"><Gift width={30} height={30} /></div>
        <div className="give-hero-info">
          <span className="give-hero-eyebrow">{"Mass delivery"}</span>
          <h2>{gift.Title || `Gift #${gift.GiftID}`}</h2>
          <div className="give-hero-facts">
            <span className="give-hero-price">{`★ ${Number(gift.Stars).toLocaleString()}`}</span>
            <span className="mono">{`#${gift.GiftID}`}</span>
            <span>{ "Up to 50 users" }</span>
          </div>
          <p>{"Each recipient gets an individually audited, retry-safe gift command."}</p>
        </div>
      </header>

      <section className="give-step">
        <h3><span>1</span>{"Recipients"}</h3>
        <label className="give-field">
          <span>{"User IDs (comma or newline separated)"}</span>
          <textarea rows={6} value={rawIDs} onChange={(event) => { setRawIDs(event.target.value); invalidate(); }} placeholder={"1000123, 1000456\n1000789"} />
        </label>
        <p className="give-note">{`${ids.length} / 50 recipients`}</p>
        {inputError && <Alert>{inputError}</Alert>}
      </section>

      <section className="give-step">
        <h3><span>2</span>{"Gift options"}</h3>
        <label className="give-field">
          <span>{"Message to recipients (optional)"}</span>
          <textarea rows={2} maxLength={128} value={message} onChange={(event) => { setMessage(event.target.value); invalidate(); }} placeholder={"Shown with the gift"} />
        </label>
        <label className="gift-switch">
          <input type="checkbox" checked={hideName} onChange={(event) => { setHideName(event.target.checked); invalidate(); }} />
          <span className="gift-switch-track" aria-hidden="true"><span /></span>
          <span>{"Hide the sender's name"}</span>
        </label>
      </section>

      <section className="give-step">
        <h3><span>3</span>{"Audit reason"}</h3>
        <label className="give-field">
          <span>{"Recorded for every recipient"}</span>
          <textarea rows={2} value={reason} onChange={(event) => { setReason(event.target.value); invalidate(); }} placeholder={"Giveaway winners, event reward, etc."} />
        </label>
      </section>

      {error && <Alert>{error}</Alert>}
      {result && (
        <div className={`give-result ${result.failed_count ? "bad" : canConfirm ? "staged" : "done"}`}>
          {result.failed_count ? <CircleAlert size={16} /> : <CheckCircle2 size={16} />}
          <strong>{`${result.status}: ${result.succeeded_count} succeeded, ${result.failed_count} failed, ${result.recipient_count} total`}</strong>
        </div>
      )}
      {result && (
        <details className="raw-details">
          <summary>{"Per-recipient results"}</summary>
          <JsonBlock value={JSON.stringify(result, null, 2)} />
        </details>
      )}

      <div className="give-actions">
        <span className="give-actions-hint">{canConfirm ? "Dry run passed. Confirm to issue the gifts." : "First run checks all recipients without issuing gifts."}</span>
        <button className={`btn icon-text ${canConfirm ? "primary" : ""}`} type="button" onClick={() => void run(armed)} disabled={busy || ids.length === 0 || !!inputError || !reason.trim() || (canConfirm && !armed)}>
          {busy ? <Loader2 size={15} className="spin" /> : <Gift size={15} />}
          {canConfirm ? "Confirm batch" : "Check batch"}
        </button>
      </div>
    </div>
  );
}
