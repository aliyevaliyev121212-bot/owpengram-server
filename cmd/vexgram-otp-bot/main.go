package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type app struct {
	db *pgxpool.Pool
	botToken string
	webhookSecret []byte
	http *http.Client
}

type tgUpdate struct {
	UpdateID int64 `json:"update_id"`
	Message *struct {
		Text string `json:"text"`
		Chat struct { ID int64 `json:"id"` } `json:"chat"`
		From struct { ID int64 `json:"id"`; FirstName string `json:"first_name"` } `json:"from"`
	} `json:"message"`
}

type otpRequest struct {
	Version string `json:"version"`
	DeliveryID string `json:"delivery_id"`
	Purpose string `json:"purpose"`
	Channel string `json:"channel"`
	Recipient string `json:"recipient"`
	Code string `json:"code"`
	ExpiresAt time.Time `json:"expires_at"`
	ExpiresIn int64 `json:"expires_in"`
	Locale string `json:"locale,omitempty"`
}

func main() {
	ctx := context.Background()
	dsn := strings.TrimSpace(os.Getenv("TELESRV_POSTGRES_DSN"))
	token := strings.TrimSpace(os.Getenv("VEXGRAM_OTP_BOT_TOKEN"))
	secret := strings.TrimSpace(os.Getenv("VEXGRAM_OTP_WEBHOOK_SECRET"))
	if dsn == "" || token == "" || secret == "" {
		log.Fatal("TELESRV_POSTGRES_DSN, VEXGRAM_OTP_BOT_TOKEN and VEXGRAM_OTP_WEBHOOK_SECRET are required")
	}
	db, err := pgxpool.New(ctx, dsn); if err != nil { log.Fatal(err) }; defer db.Close()
	if err := db.Ping(ctx); err != nil { log.Fatal(err) }
	if err := migrate(ctx, db); err != nil { log.Fatal(err) }
	a := &app{db:db, botToken:token, webhookSecret:[]byte(secret), http:&http.Client{Timeout:12*time.Second}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request){ w.WriteHeader(http.StatusOK); _,_=io.WriteString(w,"ok\n") })
	mux.HandleFunc("POST /v1/otp/deliveries", a.deliverOTP)
	addr := env("VEXGRAM_OTP_BOT_ADDR", "127.0.0.1:2800")
	server := &http.Server{Addr:addr, Handler:mux, ReadHeaderTimeout:5*time.Second, ReadTimeout:10*time.Second, WriteTimeout:10*time.Second}
	go func(){ log.Printf("VEXGRAM Telegram OTP bridge listening on %s",addr); if err:=server.ListenAndServe(); err!=nil && !errors.Is(err,http.ErrServerClosed){ log.Fatal(err) } }()
	a.pollTelegram(ctx)
}

func env(k, fallback string) string { if v:=strings.TrimSpace(os.Getenv(k)); v!="" { return v }; return fallback }

func migrate(ctx context.Context, db *pgxpool.Pool) error {
	_,err:=db.Exec(ctx,`
CREATE TABLE IF NOT EXISTS vexgram_login_numbers (
 phone TEXT PRIMARY KEY,
 telegram_user_id BIGINT NOT NULL UNIQUE,
 telegram_chat_id BIGINT NOT NULL,
 display_name TEXT NOT NULL DEFAULT '',
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 active BOOLEAN NOT NULL DEFAULT TRUE
);
CREATE TABLE IF NOT EXISTS vexgram_otp_receipts (
 delivery_id TEXT PRIMARY KEY,
 payload_hash TEXT NOT NULL,
 telegram_message_id BIGINT,
 status TEXT NOT NULL,
 expires_at TIMESTAMPTZ NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);`)
	return err
}

func (a *app) pollTelegram(ctx context.Context) {
	var offset int64
	for {
		body,_:=json.Marshal(map[string]any{"timeout":25,"offset":offset,"allowed_updates":[]string{"message"}})
		req,_:=http.NewRequestWithContext(ctx,http.MethodPost,"https://api.telegram.org/bot"+a.botToken+"/getUpdates",bytes.NewReader(body))
		req.Header.Set("Content-Type","application/json")
		resp,err:=a.http.Do(req)
		if err!=nil { log.Printf("Telegram polling: %v",err); time.Sleep(3*time.Second); continue }
		var result struct { OK bool `json:"ok"`; Result []tgUpdate `json:"result"` }
		err=json.NewDecoder(resp.Body).Decode(&result); resp.Body.Close()
		if err!=nil || !result.OK { log.Printf("Telegram getUpdates failed: %v",err); time.Sleep(3*time.Second); continue }
		for _,u:=range result.Result { if u.UpdateID>=offset { offset=u.UpdateID+1 }; if u.Message!=nil { a.handleTelegramMessage(ctx,u.Message.Chat.ID,u.Message.From.ID,u.Message.From.FirstName,u.Message.Text) } }
	}
}

func (a *app) handleTelegramMessage(ctx context.Context, chatID,userID int64, name, message string) {
	cmd:=strings.ToLower(strings.TrimSpace(strings.SplitN(message," ",2)[0]))
	switch cmd {
	case "/start","/number":
		phone,err:=a.allocateNumber(ctx,chatID,userID,name)
		if err!=nil { log.Printf("allocate number: %v",err); a.sendTelegram(chatID,"Не удалось выдать номер. Попробуй ещё раз позже."); return }
		a.sendTelegram(chatID, "Твой личный номер VEXGRAM:\n\n+"+phone[:1]+" "+phone[1:4]+"-555-01"+phone[len(phone)-2:]+"\n\nВ приложении выбери страну США (+1) и введи оставшиеся 10 цифр номера: "+phone[1:]+"\n\nКод входа придёт сюда автоматически. Номер работает только в VEXGRAM. Это внутренний номер приложения, не SIM-карта.")
	case "/status":
		var phone string
		err:=a.db.QueryRow(ctx,"SELECT phone FROM vexgram_login_numbers WHERE telegram_user_id=$1 AND active=true",userID).Scan(&phone)
		if err!=nil { a.sendTelegram(chatID,"У тебя пока нет номера. Напиши /number."); return }
		a.sendTelegram(chatID,"Твой номер VEXGRAM: +"+phone)
	default:
		a.sendTelegram(chatID,"Команды:\n/number — получить номер VEXGRAM\n/status — показать свой номер")
	}
}

func (a *app) allocateNumber(ctx context.Context, chatID,userID int64,name string)(string,error) {
	tx,err:=a.db.BeginTx(ctx,pgx.TxOptions{}); if err!=nil{return "",err}; defer tx.Rollback(ctx)
	var existing string
	err=tx.QueryRow(ctx,"SELECT phone FROM vexgram_login_numbers WHERE telegram_user_id=$1 AND active=true FOR UPDATE",userID).Scan(&existing)
	if err==nil { if e:=tx.Commit(ctx); e!=nil{return "",e}; return existing,nil }
	if !errors.Is(err,pgx.ErrNoRows){return "",err}
	areas:=[]string{"202","212","213","305","312","303","404","415","408","503","512","617","650","702","713","718","801","818","919","971","206","214","216","303","347","469"}
	for attempt:=0;attempt<80;attempt++ {
		var b [2]byte; if _,err:=rand.Read(b[:]); err!=nil{return "",err}
		area:=areas[int(b[0])%len(areas)]
		tail:=100+int(b[1])%100
		national:=area+"55501"+fmt.Sprintf("%02d",tail)
		full:="1"+national
		tag,err:=tx.Exec(ctx,`INSERT INTO vexgram_login_numbers(phone,telegram_user_id,telegram_chat_id,display_name)
VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING`,full,userID,chatID,name)
		if err!=nil{return "",err}
		if tag.RowsAffected()==1 { if err:=tx.Commit(ctx); err!=nil{return "",err}; return full,nil }
	}
	return "",fmt.Errorf("number pool exhausted")
}

func (a *app) sendTelegram(chatID int64,text string) {
	body,_:=json.Marshal(map[string]any{"chat_id":chatID,"text":text})
	req,_:=http.NewRequest(http.MethodPost,"https://api.telegram.org/bot"+a.botToken+"/sendMessage",bytes.NewReader(body))
	req.Header.Set("Content-Type","application/json")
	resp,err:=a.http.Do(req); if err!=nil {log.Printf("Telegram sendMessage: %v",err);return}; defer resp.Body.Close()
	if resp.StatusCode/100!=2 { data,_:=io.ReadAll(io.LimitReader(resp.Body,2048)); log.Printf("Telegram sendMessage status=%s body=%s",resp.Status,string(data)) }
}

func (a *app) deliverOTP(w http.ResponseWriter,r *http.Request) {
	if r.Header.Get("Content-Type")=="" || !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")),"application/json") { http.Error(w,"content type",http.StatusUnsupportedMediaType); return }
	body,err:=io.ReadAll(http.MaxBytesReader(w,r.Body,64<<10)); if err!=nil {http.Error(w,"body",http.StatusRequestEntityTooLarge);return}
	ts:=r.Header.Get("X-Telesrv-Timestamp")
	unix,err:=strconv.ParseInt(ts,10,64); if err!=nil || time.Since(time.Unix(unix,0))>5*time.Minute || time.Until(time.Unix(unix,0))>5*time.Minute {http.Error(w,"timestamp",http.StatusUnauthorized);return}
	mac:=hmac.New(sha256.New,a.webhookSecret); _,_=io.WriteString(mac,ts+"."); _,_=mac.Write(body)
	expected:="sha256="+hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected),[]byte(r.Header.Get("X-Telesrv-Signature"))) {http.Error(w,"signature",http.StatusUnauthorized);return}
	var p otpRequest
	if err:=json.Unmarshal(body,&p); err!=nil || p.Version!="1" || p.DeliveryID=="" || p.Channel!="sms" || (p.Purpose!="login_sms" && p.Purpose!="change_phone") || p.Code=="" || !p.ExpiresAt.After(time.Now()) {http.Error(w,"payload",http.StatusBadRequest);return}
	hash:=sha256.Sum256(body); fingerprint:=hex.EncodeToString(hash[:])
	var oldHash,status string
	err=a.db.QueryRow(r.Context(),"SELECT payload_hash,status FROM vexgram_otp_receipts WHERE delivery_id=$1",p.DeliveryID).Scan(&oldHash,&status)
	if err==nil {
		if oldHash!=fingerprint {http.Error(w,"idempotency conflict",http.StatusConflict);return}
		if status=="sent" {writeAccepted(w,p.DeliveryID);return}
		http.Error(w,"delivery pending",http.StatusServiceUnavailable);return
	}
	if !errors.Is(err,pgx.ErrNoRows) {http.Error(w,"database",http.StatusInternalServerError);return}
	var chatID int64
	err=a.db.QueryRow(r.Context(),"SELECT telegram_chat_id FROM vexgram_login_numbers WHERE phone=$1 AND active=true",p.Recipient).Scan(&chatID)
	if err!=nil {http.Error(w,"number not registered",http.StatusNotFound);return}
	inserted,err:=a.db.Exec(r.Context(),"INSERT INTO vexgram_otp_receipts(delivery_id,payload_hash,status,expires_at) VALUES($1,$2,'pending',$3) ON CONFLICT DO NOTHING",p.DeliveryID,fingerprint,p.ExpiresAt)
	if err!=nil {http.Error(w,"database",http.StatusInternalServerError);return}
	if inserted.RowsAffected()==0 {
		var currentHash,currentStatus string
		if e:=a.db.QueryRow(r.Context(),"SELECT payload_hash,status FROM vexgram_otp_receipts WHERE delivery_id=$1",p.DeliveryID).Scan(&currentHash,&currentStatus); e!=nil {http.Error(w,"receipt lookup",http.StatusInternalServerError);return}
		if currentHash!=fingerprint {http.Error(w,"idempotency conflict",http.StatusConflict);return}
		if currentStatus=="sent" {writeAccepted(w,p.DeliveryID);return}
		http.Error(w,"delivery already in progress",http.StatusServiceUnavailable);return
	}
	var messageID int64
	err=a.sendCodeMessage(chatID,p.Code,p.ExpiresIn,&messageID)
	if err!=nil {_,_=a.db.Exec(r.Context(),"UPDATE vexgram_otp_receipts SET status='failed' WHERE delivery_id=$1",p.DeliveryID); http.Error(w,"telegram delivery failed",http.StatusBadGateway);return}
	_,err=a.db.Exec(r.Context(),"UPDATE vexgram_otp_receipts SET status='sent',telegram_message_id=$2 WHERE delivery_id=$1",p.DeliveryID,messageID)
	if err!=nil {http.Error(w,"receipt update",http.StatusInternalServerError);return}
	writeAccepted(w,p.DeliveryID)
}

func (a *app) sendCodeMessage(chatID int64,code string,ttl int64,out *int64) error {
	body,_:=json.Marshal(map[string]any{"chat_id":chatID,"text":"Код входа VEXGRAM: "+code+"\n\nДействует примерно "+strconv.FormatInt(ttl,10)+" сек. Никому не пересылай этот код."})
	req,_:=http.NewRequest(http.MethodPost,"https://api.telegram.org/bot"+a.botToken+"/sendMessage",bytes.NewReader(body))
	req.Header.Set("Content-Type","application/json")
	resp,err:=a.http.Do(req); if err!=nil{return err}; defer resp.Body.Close()
	var result struct { OK bool `json:"ok"`; Result struct { MessageID int64 `json:"message_id"` } `json:"result"`; Description string `json:"description"` }
	if err:=json.NewDecoder(resp.Body).Decode(&result); err!=nil{return err}
	if !result.OK || resp.StatusCode/100!=2{return fmt.Errorf("Telegram API: %s",result.Description)}
	*out=result.Result.MessageID
	return nil
}

func writeAccepted(w http.ResponseWriter,id string) { w.Header().Set("Content-Type","application/json"); w.WriteHeader(http.StatusOK); _=json.NewEncoder(w).Encode(map[string]any{"accepted":true,"message_id":"tg_"+id}) }
