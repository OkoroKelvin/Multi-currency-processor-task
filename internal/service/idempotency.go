package service

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/user/multi-currency-processor/internal/constants"

	"github.com/google/uuid"

	"github.com/user/multi-currency-processor/internal/domain"
	"github.com/user/multi-currency-processor/internal/repository"
)

type IdempotencyService struct {
	repo repository.IdempotencyRepository
	ttl  time.Duration
}

func NewIdempotencyService(repo repository.IdempotencyRepository, ttl time.Duration) *IdempotencyService {
	return &IdempotencyService{
		repo: repo,
		ttl:  ttl,
	}
}

type IdempotencyCheckResult struct {
	IsDuplicate   bool
	TransactionID uuid.UUID
	RequestHash   string
}

func (s *IdempotencyService) CheckIdempotency(ctx context.Context, key string, requestData interface{}) (*IdempotencyCheckResult, error) {
	requestHash := s.hashRequest(requestData)

	existingRecord, err := s.repo.Get(ctx, key)
	if err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToCheckIdempotency, err)
	}

	if existingRecord == nil {
		return &IdempotencyCheckResult{
			IsDuplicate: false,
			RequestHash: requestHash,
		}, nil
	}

	if existingRecord.RequestHash != requestHash {
		return nil, fmt.Errorf(constants.ErrIdempotencyKeyReused)
	}

	return &IdempotencyCheckResult{
		IsDuplicate:   true,
		TransactionID: existingRecord.TransactionID,
		RequestHash:   requestHash,
	}, nil
}

func (s *IdempotencyService) StoreIdempotencyRecord(ctx context.Context, tx *sql.Tx, key string, txn *domain.Transaction, requestHash string) error {
	responseBody, _ := json.Marshal(txn)
	record := &repository.IdempotencyRecord{
		Key:            key,
		TransactionID:  txn.ID,
		RequestHash:    requestHash,
		ResponseStatus: 200,
		ResponseBody:   responseBody,
		CreatedAt:      time.Now().UTC(),
		ExpiresAt:      time.Now().UTC().Add(s.ttl),
	}
	return s.repo.Create(ctx, tx, record)
}

func (s *IdempotencyService) hashRequest(data interface{}) string {
	jsonData, _ := json.Marshal(data)
	hash := sha256.Sum256(jsonData)
	return hex.EncodeToString(hash[:])
}
