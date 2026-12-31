package main

import (
	"context"
	"strings"

	"github.com/Em1rGuven/ticketBooking/booking-service/errs"
	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc/metadata"
)

type Claims struct {
	UserID  int  `json:"user_id"`
	IsAdmin bool `json:"is_admin"`
	jwt.RegisteredClaims
}

const check_bearer string = "Bearer "

func CheckMetadata(ctx context.Context) (*Claims, error) {
	if ctx.Err() != nil {
		return nil, errs.ConnectionClosed
	}
	tokenString, err := GetJWT(ctx)
	if err != nil {
		return nil, err
	}
	return CheckJWT(ctx, tokenString)
}

func GetJWT(ctx context.Context) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", errs.MetadataNotFound
	}

	vals := md.Get("authorization")
	if len(vals) == 0 {
		return "", errs.CannotGetMetadata
	}

	authorization := vals[0]
	if len(authorization) <= len(check_bearer) || !strings.HasPrefix(authorization, check_bearer) {
		return "", errs.InvalidAuthorizationFormat
	}
	return strings.TrimPrefix(authorization, check_bearer), nil
}

func CheckJWT(ctx context.Context, tokenString string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errs.InvalidSignMethod
		}
		return JWT_SECRET, nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errs.InvalidToken
	}
	return claims, nil
}
