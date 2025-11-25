package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/kshitijporwal/fundstransfer/internal/repository"
	"github.com/kshitijporwal/fundstransfer/internal/service"
	"github.com/kshitijporwal/fundstransfer/internal/transport/http/dto"
	"github.com/kshitijporwal/fundstransfer/internal/transport/http/validation"
)

type Handler struct {
	svc service.Service
}

func New(svc service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, validation.ErrInvalidJSONPayload.Error())
		return
	}

	if err := validation.ValidateAccountID(req.AccountID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	balance, err := validation.ParseInitialBalance(req.InitialBalance)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.svc.CreateAccount(r.Context(), req.AccountID, balance); err != nil {
		status, msg := classifyError(err)
		writeError(w, status, msg)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) GetAccount(w http.ResponseWriter, r *http.Request) {
	accountID, err := validation.ParseAccountIDParam(chi.URLParam(r, "accountID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	account, err := h.svc.GetAccount(r.Context(), accountID)
	if err != nil {
		status, msg := classifyError(err)
		writeError(w, status, msg)
		return
	}

	writeJSON(w, http.StatusOK, dto.AccountResponse{
		AccountID: account.ID,
		Balance:   account.Balance.String(),
	})
}

func (h *Handler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, validation.ErrInvalidJSONPayload.Error())
		return
	}

	if err := validation.ValidateAccountID(req.SourceAccountID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validation.ValidateAccountID(req.DestinationAccountID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validation.ValidateDistinctAccounts(req.SourceAccountID, req.DestinationAccountID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	amount, err := validation.ParseAmount(req.Amount)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	tx, err := h.svc.Transfer(r.Context(), req.SourceAccountID, req.DestinationAccountID, amount)
	if err != nil {
		status, msg := classifyError(err)
		writeError(w, status, msg)
		return
	}

	writeJSON(w, http.StatusCreated, dto.CreateTransactionResponse{
		TransactionID: tx.ID,
		Amount:        tx.Amount.String(),
	})
}

func classifyError(err error) (int, string) {
	switch {
	case errors.Is(err, validation.ErrInvalidAccountID),
		errors.Is(err, validation.ErrInvalidAmount),
		errors.Is(err, validation.ErrInvalidJSONPayload),
		errors.Is(err, validation.ErrSameAccountIdentifier),
		errors.Is(err, service.ErrInvalidAmount),
		errors.Is(err, service.ErrInvalidID),
		errors.Is(err, service.ErrSameAccount):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, repository.ErrAccountNotFound):
		return http.StatusNotFound, err.Error()
	case errors.Is(err, repository.ErrAccountAlreadyExists):
		return http.StatusConflict, err.Error()
	case errors.Is(err, repository.ErrInsufficientFunds):
		return http.StatusUnprocessableEntity, err.Error()
	default:
		// Fallback: check for PostgreSQL errors that might have been wrapped
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return http.StatusConflict, "account already exists"
		}
		return http.StatusInternalServerError, "internal server error"
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
