package api

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"hash"
	"strings"
	"unicode/utf8"

	"github.com/fastschema/qjs"
)

func crypto_get_hash(algorithm string) (func() hash.Hash, error) {
	switch strings.ToLower(algorithm) {
	case "md5":
		return md5.New, nil
	case "sha1":
		return sha1.New, nil
	case "sha256":
		return sha256.New, nil
	case "sha512":
		return sha512.New, nil
	default:
		return nil, fmt.Errorf("unsupported hash algorithm: %s", algorithm)
	}
}

func crypto_hash(this *qjs.This) (*qjs.Value, error) {
	args := this.Args()

	if len(args) < 2 || !args[0].IsString() || !args[1].IsString() {
		return nil, fmt.Errorf("expected algorithm and data strings")
	}

	algorithm := args[0].String()
	data := args[1].String()

	hashFunc, err := crypto_get_hash(algorithm)
	if err != nil {
		return nil, err
	}

	h := hashFunc()
	h.Write([]byte(data))

	result := hex.EncodeToString(h.Sum(nil))

	return this.Context().NewString(result), nil
}

func crypto_hmac(this *qjs.This) (*qjs.Value, error) {
	args := this.Args()

	if len(args) < 3 || !args[0].IsString() ||
		!args[1].IsString() || !args[2].IsString() {
		return nil, fmt.Errorf("expected algorithm, key and data strings")
	}

	algorithm := args[0].String()
	key := args[1].String()
	data := args[2].String()

	hashFunc, err := crypto_get_hash(algorithm)
	if err != nil {
		return nil, err
	}

	h := hmac.New(hashFunc, []byte(key))
	h.Write([]byte(data))

	result := hex.EncodeToString(h.Sum(nil))

	return this.Context().NewString(result), nil
}

func crypto_base64_encode(this *qjs.This) (*qjs.Value, error) {
	args := this.Args()

	if len(args) < 1 || !args[0].IsString() {
		return nil, fmt.Errorf("expected data string")
	}

	result := base64.StdEncoding.EncodeToString(
		[]byte(args[0].String()),
	)

	return this.Context().NewString(result), nil
}

func crypto_base64_decode(this *qjs.This) (*qjs.Value, error) {
	args := this.Args()

	if len(args) < 1 || !args[0].IsString() {
		return nil, fmt.Errorf("expected base64 string")
	}

	result, err := base64.StdEncoding.DecodeString(args[0].String())
	if err != nil {
		return nil, err
	}

	if !utf8.Valid(result) {
		return nil, fmt.Errorf("decoded data is not valid utf-8")
	}

	return this.Context().NewString(string(result)), nil
}

func crypto_module(ctx *qjs.Context) *qjs.Value {
	module := ctx.NewObject()

	module.SetPropertyStr("hash", ctx.Function(crypto_hash))
	module.SetPropertyStr("hmac", ctx.Function(crypto_hmac))
	module.SetPropertyStr("base64Encode", ctx.Function(crypto_base64_encode))
	module.SetPropertyStr("base64Decode", ctx.Function(crypto_base64_decode))

	return module
}
