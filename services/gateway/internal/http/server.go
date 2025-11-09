package http

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	authv1 "github.com/mari-labs/wallet/proto/gen/go/auth/v1"
	notificationv1 "github.com/mari-labs/wallet/proto/gen/go/notification/v1"
	qrv1 "github.com/mari-labs/wallet/proto/gen/go/qr/v1"
	walletv1 "github.com/mari-labs/wallet/proto/gen/go/wallet/v1"
	"github.com/mari-labs/wallet/services/gateway/internal/config"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Server struct {
	httpServer         *http.Server
	authClient         authv1.AuthServiceClient
	qrClient           qrv1.QrServiceClient
	walletClient       walletv1.WalletServiceClient
	notificationClient notificationv1.NotificationServiceClient
}

func New(cfg *config.Config, authClient authv1.AuthServiceClient, qrClient qrv1.QrServiceClient, walletClient walletv1.WalletServiceClient, notificationClient notificationv1.NotificationServiceClient) *Server {
	router := chi.NewRouter()

	s := &Server{
		authClient:         authClient,
		qrClient:           qrClient,
		walletClient:       walletClient,
		notificationClient: notificationClient,
		httpServer: &http.Server{
			Addr:         cfg.HTTP.Addr,
			Handler:      router,
			ReadTimeout:  cfg.HTTP.ReadTimeout,
			WriteTimeout: cfg.HTTP.WriteTimeout,
		},
	}

	router.Get("/healthz", s.handleHealth)
	router.Post("/auth/magic-link", s.handleRequestMagicLink)
	router.Post("/qr/payment", s.handleGenerateQR)
	router.Post("/qr/decode", s.handleDecodeQR)
	router.Get("/wallet/balance", s.handleWalletBalance)
	router.Get("/wallet/transactions", s.handleWalletTransactions)
	router.Post("/notifications/email", s.handleSendEmailNotification)
	router.Post("/notifications/push", s.handleSendPushNotification)

	return s
}

func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type requestMagicLinkPayload struct {
	Email string `json:"email"`
}

type requestMagicLinkResponse struct {
	Status    string    `json:"status"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (s *Server) handleRequestMagicLink(w http.ResponseWriter, r *http.Request) {
	var payload requestMagicLinkPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, responseError("invalid JSON payload"))
		return
	}
	if payload.Email == "" {
		writeJSON(w, http.StatusBadRequest, responseError("email is required"))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	resp, err := s.authClient.RequestMagicLink(ctx, &authv1.RequestMagicLinkRequest{
		Email: payload.Email,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	var expires time.Time
	if resp.GetExpiresAt() != nil {
		expires = resp.GetExpiresAt().AsTime()
	}
	writeJSON(w, http.StatusAccepted, requestMagicLinkResponse{
		Status:    "link_sent",
		ExpiresAt: expires,
	})
}

type generateQrPayload struct {
	ChainID      uint32 `json:"chain_id"`
	Address      string `json:"address"`
	Amount       string `json:"amount"`
	TokenAddress string `json:"token_contract"`
	Memo         string `json:"memo"`
	ExpiresAt    string `json:"expires_at"`
}

type generateQrResponse struct {
	Payload   string     `json:"payload"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

func (s *Server) handleGenerateQR(w http.ResponseWriter, r *http.Request) {
	var payload generateQrPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, responseError("invalid JSON payload"))
		return
	}

	var expires *timestamppb.Timestamp
	if payload.ExpiresAt != "" {
		ts, err := time.Parse(time.RFC3339, payload.ExpiresAt)
		if err != nil {
			writeJSON(w, http.StatusUnprocessableEntity, responseError("invalid expires_at"))
			return
		}
		expires = timestamppb.New(ts)
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	resp, err := s.qrClient.GeneratePayment(ctx, &qrv1.GeneratePaymentRequest{
		ChainId:       payload.ChainID,
		Address:       payload.Address,
		Amount:        payload.Amount,
		TokenContract: payload.TokenAddress,
		Memo:          payload.Memo,
		ExpiresAt:     expires,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	var expiresAt *time.Time
	if resp.GetExpiresAt() != nil {
		t := resp.GetExpiresAt().AsTime()
		expiresAt = &t
	}
	writeJSON(w, http.StatusCreated, generateQrResponse{
		Payload:   resp.GetPayload(),
		ExpiresAt: expiresAt,
	})
}

type decodeQrPayload struct {
	Payload string `json:"payload"`
}

func (s *Server) handleDecodeQR(w http.ResponseWriter, r *http.Request) {
	var payload decodeQrPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, responseError("invalid JSON payload"))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	resp, err := s.qrClient.DecodePayload(ctx, &qrv1.DecodePayloadRequest{
		Payload: payload.Payload,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	var expires *time.Time
	if resp.GetExpiresAt() != nil {
		t := resp.GetExpiresAt().AsTime()
		expires = &t
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"type":           resp.GetType(),
		"chain_id":       resp.GetChainId(),
		"address":        resp.GetAddress(),
		"amount":         resp.GetAmount(),
		"token_contract": resp.GetTokenContract(),
		"memo":           resp.GetMemo(),
		"expires_at":     expires,
		"expired":        resp.GetExpired(),
	})
}

func (s *Server) handleWalletBalance(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		writeJSON(w, http.StatusBadRequest, responseError("user_id is required"))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	resp, err := s.walletClient.GetBalance(ctx, &walletv1.GetBalanceRequest{
		UserId: userID,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"balances": resp.GetBalances(),
	})
}

func (s *Server) handleWalletTransactions(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		writeJSON(w, http.StatusBadRequest, responseError("user_id is required"))
		return
	}
	pageSizeStr := r.URL.Query().Get("page_size")
	pageToken := r.URL.Query().Get("page_token")
	pageSize := 0
	if pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil {
			pageSize = ps
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	resp, err := s.walletClient.ListTransactions(ctx, &walletv1.ListTransactionsRequest{
		UserId:    userID,
		PageSize:  uint32(pageSize),
		PageToken: pageToken,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"transactions":    resp.GetTransactions(),
		"next_page_token": resp.GetNextPageToken(),
	})
}

type sendEmailPayload struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type sendNotificationResponse struct {
	ID         string    `json:"id"`
	AcceptedAt time.Time `json:"accepted_at"`
}

func (s *Server) handleSendEmailNotification(w http.ResponseWriter, r *http.Request) {
	var payload sendEmailPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, responseError("invalid JSON payload"))
		return
	}
	if payload.To == "" || payload.Subject == "" || payload.Body == "" {
		writeJSON(w, http.StatusBadRequest, responseError("to, subject, and body are required"))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	resp, err := s.notificationClient.SendEmail(ctx, &notificationv1.SendEmailRequest{
		To:      payload.To,
		Subject: payload.Subject,
		Body:    payload.Body,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	var accepted time.Time
	if resp.GetAcceptedAt() != nil {
		accepted = resp.GetAcceptedAt().AsTime()
	}
	writeJSON(w, http.StatusAccepted, sendNotificationResponse{
		ID:         resp.GetId(),
		AcceptedAt: accepted,
	})
}

type sendPushPayload struct {
	DeviceToken string            `json:"device_token"`
	Title       string            `json:"title"`
	Body        string            `json:"body"`
	Metadata    map[string]string `json:"metadata"`
}

func (s *Server) handleSendPushNotification(w http.ResponseWriter, r *http.Request) {
	var payload sendPushPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, responseError("invalid JSON payload"))
		return
	}
	if payload.DeviceToken == "" || payload.Title == "" || payload.Body == "" {
		writeJSON(w, http.StatusBadRequest, responseError("device_token, title, and body are required"))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	resp, err := s.notificationClient.SendPush(ctx, &notificationv1.SendPushRequest{
		DeviceToken: payload.DeviceToken,
		Title:       payload.Title,
		Body:        payload.Body,
		Metadata:    payload.Metadata,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}

	var accepted time.Time
	if resp.GetAcceptedAt() != nil {
		accepted = resp.GetAcceptedAt().AsTime()
	}
	writeJSON(w, http.StatusAccepted, sendNotificationResponse{
		ID:         resp.GetId(),
		AcceptedAt: accepted,
	})
}

func writeGRPCError(w http.ResponseWriter, err error) {
	st, ok := status.FromError(err)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, responseError("upstream error"))
		return
	}

	switch st.Code() {
	case codes.InvalidArgument, codes.FailedPrecondition, codes.NotFound:
		writeJSON(w, http.StatusUnprocessableEntity, responseError(st.Message()))
	default:
		writeJSON(w, http.StatusInternalServerError, responseError("upstream error"))
	}
}

func responseError(msg string) map[string]string {
	return map[string]string{"error": msg}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
