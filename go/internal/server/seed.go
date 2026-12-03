package server

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/smallbatch-apps/line-item/go/internal/apitoken"
	"github.com/smallbatch-apps/line-item/go/internal/billing"
	"github.com/smallbatch-apps/line-item/go/internal/db/dbq"
)

// Seed creates an org with one admin and returns that admin's CLI token.
// It stands in for sign-up until the web app exists.
func Seed(ctx context.Context, pool *pgxpool.Pool, orgSlug, orgName, userName string) (string, error) {
	token := apitoken.New()
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := dbq.New(tx)
		org, err := q.CreateOrg(ctx, dbq.CreateOrgParams{Slug: orgSlug, Name: orgName})
		if err != nil {
			return err
		}
		user, err := q.CreateUser(ctx, userName)
		if err != nil {
			return err
		}
		if err := q.AddMember(ctx, dbq.AddMemberParams{OrgID: org, UserID: user, Role: "admin"}); err != nil {
			return err
		}
		if err := billing.StartTrial(ctx, q, org); err != nil {
			return err
		}
		return q.CreateToken(ctx, dbq.CreateTokenParams{OrgID: org, UserID: user, TokenHash: apitoken.Hash(token)})
	})
	return token, err
}
