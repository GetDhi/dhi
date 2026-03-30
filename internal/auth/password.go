package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

const passwordAlgorithm = "argon2id"

type PasswordHasher struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
	keyLength   uint32
	saltLength  uint32
}

func NewPasswordHasher() PasswordHasher {
	return PasswordHasher{
		memory:      64 * 1024,
		iterations:  3,
		parallelism: 2,
		keyLength:   32,
		saltLength:  16,
	}
}

func (h PasswordHasher) Hash(password string) (string, string, error) {
	salt := make([]byte, h.saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", "", fmt.Errorf("read salt: %w", err)
	}

	key := argon2.IDKey([]byte(password), salt, h.iterations, h.memory, h.parallelism, h.keyLength)
	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		h.memory,
		h.iterations,
		h.parallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	), passwordAlgorithm, nil
}

func (h PasswordHasher) Verify(password, encoded string) (bool, bool, error) {
	params, salt, expected, err := parseArgon2ID(encoded)
	if err != nil {
		return false, false, err
	}

	actual := argon2.IDKey([]byte(password), salt, params.iterations, params.memory, params.parallelism, uint32(len(expected)))
	match := subtle.ConstantTimeCompare(actual, expected) == 1
	needsRehash := params.memory != h.memory ||
		params.iterations != h.iterations ||
		params.parallelism != h.parallelism ||
		uint32(len(expected)) != h.keyLength

	return match, needsRehash, nil
}

type argon2Params struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
}

func parseArgon2ID(encoded string) (argon2Params, []byte, []byte, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 {
		return argon2Params{}, nil, nil, errors.New("invalid argon2id hash format")
	}
	if parts[1] != "argon2id" {
		return argon2Params{}, nil, nil, errors.New("unsupported password algorithm")
	}
	if parts[2] != "v=19" {
		return argon2Params{}, nil, nil, errors.New("unsupported argon2id version")
	}

	params, err := parseArgon2Params(parts[3])
	if err != nil {
		return argon2Params{}, nil, nil, err
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return argon2Params{}, nil, nil, fmt.Errorf("decode argon2id salt: %w", err)
	}

	key, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return argon2Params{}, nil, nil, fmt.Errorf("decode argon2id key: %w", err)
	}

	return params, salt, key, nil
}

func parseArgon2Params(raw string) (argon2Params, error) {
	values := strings.Split(raw, ",")
	if len(values) != 3 {
		return argon2Params{}, errors.New("invalid argon2id params")
	}

	var params argon2Params
	for _, value := range values {
		parts := strings.SplitN(value, "=", 2)
		if len(parts) != 2 {
			return argon2Params{}, errors.New("invalid argon2id param entry")
		}

		switch parts[0] {
		case "m":
			parsed, err := strconv.ParseUint(parts[1], 10, 32)
			if err != nil {
				return argon2Params{}, fmt.Errorf("parse argon2id memory: %w", err)
			}
			params.memory = uint32(parsed)
		case "t":
			parsed, err := strconv.ParseUint(parts[1], 10, 32)
			if err != nil {
				return argon2Params{}, fmt.Errorf("parse argon2id iterations: %w", err)
			}
			params.iterations = uint32(parsed)
		case "p":
			parsed, err := strconv.ParseUint(parts[1], 10, 8)
			if err != nil {
				return argon2Params{}, fmt.Errorf("parse argon2id parallelism: %w", err)
			}
			params.parallelism = uint8(parsed)
		default:
			return argon2Params{}, errors.New("unknown argon2id param")
		}
	}

	return params, nil
}
