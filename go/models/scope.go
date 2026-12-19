package models

import (
	"context"

	"go.laravel.com/model"
)

// ScopedUserIDs mirrors PHP QueueMonitorService::getScopedUserIds:
// admin/superadmin = global (all=true, ids nil); SP = self + own SSPs +
// own customers + SSPs' customers; SSP = self + direct children;
// customer = self only. Used by queue monitor, reports and dashboard
// statistics so every panel scopes identically.
func ScopedUserIDs(ctx context.Context, actor *User) (ids []int64, all bool, err error) {
	if actor == nil {
		return nil, false, nil
	}
	if actor.IsAdmin() {
		return nil, true, nil
	}
	ids = []int64{actor.ID}
	switch actor.Role {
	case RoleSSP:
		children, err := model.Query[User]().WhereEq("parent_id", actor.ID).Get(ctx)
		if err != nil {
			return nil, false, err
		}
		for _, c := range children {
			ids = append(ids, c.ID)
		}
	case RoleSP:
		children, err := model.Query[User]().WhereEq("parent_id", actor.ID).Get(ctx)
		if err != nil {
			return nil, false, err
		}
		var sspIDs []int64
		for _, c := range children {
			ids = append(ids, c.ID)
			if c.Role == RoleSSP {
				sspIDs = append(sspIDs, c.ID)
			}
		}
		if len(sspIDs) > 0 {
			grand, err := model.Query[User]().WhereIn("parent_id", sspIDs).Get(ctx)
			if err != nil {
				return nil, false, err
			}
			for _, c := range grand {
				ids = append(ids, c.ID)
			}
		}
	}
	seen := map[int64]bool{}
	uniq := ids[:0]
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			uniq = append(uniq, id)
		}
	}
	return uniq, false, nil
}

// InScope reports whether targetUserID is visible to actor.
func InScope(ctx context.Context, actor *User, targetUserID int64) (bool, error) {
	ids, all, err := ScopedUserIDs(ctx, actor)
	if err != nil || all {
		return all, err
	}
	for _, id := range ids {
		if id == targetUserID {
			return true, nil
		}
	}
	return false, nil
}
