package main

import (
    "encoding/json"
    "net/http"
    "strconv"
)

func (s *server) handleStarGiftBatchHistoryAPI(w http.ResponseWriter, r *http.Request) {
    if s.read == nil || s.read.pool == nil { http.Error(w, "database unavailable", http.StatusServiceUnavailable); return }
    limit := 25
    if raw := r.URL.Query().Get("limit"); raw != "" {
        value, err := strconv.Atoi(raw)
        if err != nil || value < 1 || value > 100 { http.Error(w, "limit must be between 1 and 100", http.StatusBadRequest); return }
        limit = value
    }
    rows, err := s.read.pool.Query(r.Context(), "SELECT jsonb_build_object('batch_id', b.batch_id, 'creator', b.creator, 'gift_id', b.gift_id::text, 'reason', b.reason, 'status', b.status, 'recipient_count', b.recipient_count, 'succeeded_count', b.succeeded_count, 'failed_count', b.failed_count, 'sold_out_count', b.sold_out_count, 'created_at', b.created_at, 'items', COALESCE((SELECT jsonb_agg(jsonb_build_object('recipient_user_id', i.recipient_user_id::text, 'status', i.status, 'attempt_count', i.attempt_count, 'gift_instance_id', i.gift_instance_id, 'error_code', i.error_code) ORDER BY i.recipient_user_id) FROM admin_star_gift_batch_items i WHERE i.batch_id = b.batch_id), '[]'::jsonb)) FROM admin_star_gift_batches b ORDER BY b.created_at DESC LIMIT $1", limit)
    if err != nil { http.Error(w, "could not load gift batch history", http.StatusInternalServerError); return }
    defer rows.Close()
    result := make([]json.RawMessage, 0, limit)
    for rows.Next() {
        var item []byte
        if err := rows.Scan(&item); err != nil { http.Error(w, "could not read gift batch history", http.StatusInternalServerError); return }
        result = append(result, json.RawMessage(item))
    }
    if err := rows.Err(); err != nil { http.Error(w, "could not read gift batch history", http.StatusInternalServerError); return }
    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(map[string]any{"rows": result})
}