package qr

import (
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/crc32"
	"math/big"
	"strings"
	"time"
)

const (
	payloadVersion            = 1
	payloadTypePaymentRequest = 1
	maxMemoLength             = 64
	addressLength             = 20
	tokenContractLength       = 20
	amountLength              = 16
	headerLength              = 1 + 1 + 4 + addressLength + amountLength + tokenContractLength + 1
	expiresLength             = 8
	checksumLength            = 4
	minPayloadLength          = headerLength + expiresLength + checksumLength
)

var (
	base32Encoding      = base32.StdEncoding.WithPadding(base32.NoPadding)
	ErrInvalidVersion   = errors.New("unsupported payload version")
	ErrInvalidType      = errors.New("unsupported payload type")
	ErrInvalidChecksum  = errors.New("invalid payload checksum")
	ErrInvalidAddress   = errors.New("invalid address")
	ErrInvalidToken     = errors.New("invalid token contract")
	ErrMemoTooLong      = fmt.Errorf("memo must be <= %d bytes", maxMemoLength)
	ErrInvalidPayload   = errors.New("invalid payload")
	ErrInvalidChainID   = errors.New("chain id must be greater than zero")
	ErrInvalidBase32    = errors.New("invalid base32 payload")
	ErrInvalidAmount    = errors.New("invalid amount")
	ErrInvalidExpiresAt = errors.New("invalid expires_at")
)

type PaymentRequest struct {
	ChainID      uint32
	Address      string
	Amount       *big.Int
	TokenAddress string
	Memo         string
	ExpiresAt    time.Time
}

type DecodedPayload struct {
	Type         uint8
	ChainID      uint32
	Address      string
	Amount       *big.Int
	TokenAddress string
	Memo         string
	ExpiresAt    time.Time
	Expired      bool
}

func EncodePayment(req PaymentRequest, now time.Time) (string, error) {
	if req.ChainID == 0 {
		return "", ErrInvalidChainID
	}
	if len(req.Memo) > maxMemoLength {
		return "", ErrMemoTooLong
	}

	addressBytes, err := parseHexAddress(req.Address)
	if err != nil {
		return "", err
	}

	tokenBytes, err := parseOptionalAddress(req.TokenAddress)
	if err != nil {
		return "", err
	}

	memoBytes := []byte(req.Memo)
	if len(memoBytes) > maxMemoLength {
		return "", ErrMemoTooLong
	}

	amountBytes, err := serializeAmount(req.Amount)
	if err != nil {
		return "", err
	}

	payloadSize := headerLength + len(memoBytes) + expiresLength + checksumLength
	buf := make([]byte, payloadSize)
	offset := 0

	buf[offset] = payloadVersion
	offset++

	buf[offset] = payloadTypePaymentRequest
	offset++

	binary.BigEndian.PutUint32(buf[offset:], req.ChainID)
	offset += 4

	copy(buf[offset:], addressBytes)
	offset += addressLength

	copy(buf[offset:], amountBytes)
	offset += amountLength

	copy(buf[offset:], tokenBytes)
	offset += tokenContractLength

	buf[offset] = uint8(len(memoBytes))
	offset++

	copy(buf[offset:], memoBytes)
	offset += len(memoBytes)

	expiresAt := uint64(0)
	if !req.ExpiresAt.IsZero() {
		if req.ExpiresAt.Before(now) {
			return "", ErrInvalidExpiresAt
		}
		expiresAt = uint64(req.ExpiresAt.Unix())
	}
	binary.BigEndian.PutUint64(buf[offset:], expiresAt)
	offset += expiresLength

	checksum := crc32.ChecksumIEEE(buf[:offset])
	binary.BigEndian.PutUint32(buf[offset:], checksum)

	encoded := base32Encoding.EncodeToString(buf)
	return strings.ToLower(encoded), nil
}

func DecodePayload(payload string, now time.Time) (*DecodedPayload, error) {
	payload = strings.TrimSpace(payload)
	if payload == "" {
		return nil, ErrInvalidPayload
	}

	raw, err := base32Encoding.DecodeString(strings.ToUpper(payload))
	if err != nil {
		return nil, ErrInvalidBase32
	}

	if len(raw) < minPayloadLength {
		return nil, ErrInvalidPayload
	}

	checksumOffset := len(raw) - checksumLength
	expectedChecksum := crc32.ChecksumIEEE(raw[:checksumOffset])
	if expectedChecksum != binary.BigEndian.Uint32(raw[checksumOffset:]) {
		return nil, ErrInvalidChecksum
	}

	offset := 0
	version := raw[offset]
	offset++
	if version != payloadVersion {
		return nil, ErrInvalidVersion
	}

	typ := raw[offset]
	offset++
	if typ != payloadTypePaymentRequest {
		return nil, ErrInvalidType
	}

	chainID := binary.BigEndian.Uint32(raw[offset:])
	offset += 4

	addressBytes := make([]byte, addressLength)
	copy(addressBytes, raw[offset:offset+addressLength])
	offset += addressLength

	amountBytes := make([]byte, amountLength)
	copy(amountBytes, raw[offset:offset+amountLength])
	offset += amountLength

	tokenBytes := make([]byte, tokenContractLength)
	copy(tokenBytes, raw[offset:offset+tokenContractLength])
	offset += tokenContractLength

	memoLen := int(raw[offset])
	offset++
	if memoLen > maxMemoLength || offset+memoLen+expiresLength != checksumOffset {
		return nil, ErrInvalidPayload
	}

	memo := string(raw[offset : offset+memoLen])
	offset += memoLen

	expires := binary.BigEndian.Uint64(raw[offset:])
	offset += expiresLength

	address := "0x" + strings.ToLower(hex.EncodeToString(addressBytes))
	token := ""
	if !isZero(tokenBytes) {
		token = "0x" + strings.ToLower(hex.EncodeToString(tokenBytes))
	}

	amount := bytesToBigInt(amountBytes)
	expiresAt := time.Time{}
	if expires != 0 {
		expiresAt = time.Unix(int64(expires), 0).UTC()
	}

	expired := false
	if !expiresAt.IsZero() && now.After(expiresAt) {
		expired = true
	}

	return &DecodedPayload{
		Type:         typ,
		ChainID:      chainID,
		Address:      address,
		Amount:       amount,
		TokenAddress: token,
		Memo:         memo,
		ExpiresAt:    expiresAt,
		Expired:      expired,
	}, nil
}

func parseHexAddress(input string) ([]byte, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, ErrInvalidAddress
	}
	if strings.HasPrefix(input, "0x") || strings.HasPrefix(input, "0X") {
		input = input[2:]
	}
	if len(input) != addressLength*2 {
		return nil, ErrInvalidAddress
	}
	bytes, err := hex.DecodeString(input)
	if err != nil {
		return nil, ErrInvalidAddress
	}
	return bytes, nil
}

func parseOptionalAddress(input string) ([]byte, error) {
	if strings.TrimSpace(input) == "" {
		return make([]byte, tokenContractLength), nil
	}
	bytes, err := parseHexAddress(input)
	if err != nil {
		return nil, ErrInvalidToken
	}
	return bytes, nil
}

func serializeAmount(amount *big.Int) ([]byte, error) {
	buf := make([]byte, amountLength)
	if amount == nil {
		return buf, nil
	}
	if amount.Sign() < 0 {
		return nil, ErrInvalidAmount
	}
	bytes := amount.Bytes()
	if len(bytes) > amountLength {
		return nil, ErrInvalidAmount
	}
	copy(buf[amountLength-len(bytes):], bytes)
	return buf, nil
}

func bytesToBigInt(data []byte) *big.Int {
	v := new(big.Int).SetBytes(data)
	if v.Sign() == 0 {
		return nil
	}
	return v
}

func isZero(data []byte) bool {
	for _, b := range data {
		if b != 0 {
			return false
		}
	}
	return true
}
