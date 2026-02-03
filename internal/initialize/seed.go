package initialize

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/repo"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/zap"
)

// Default Permissions
var defaultPermissions = []model.Permission{
	// Reels
	{Slug: "reels.approve", Name: "Approve Reels", Description: "Can approve uploaded reels", Module: "reels"},
	{Slug: "reels.reject", Name: "Reject Reels", Description: "Can reject uploaded reels", Module: "reels"},
	{Slug: "reels.delete", Name: "Delete Reels", Description: "Can delete any reel", Module: "reels"},
	// Users
	{Slug: "users.manage", Name: "Manage Users", Description: "Can manage user accounts", Module: "users"},
	// System
	{Slug: "system.manage", Name: "Manage System", Description: "Full system access", Module: "system"},
}

// Default Roles
const (
	RoleSuperAdmin = "super_admin"
	RoleModerator  = "moderator"
)

func SeedPermissionsAndRoles() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db := global.MongoDB.Database(global.Config.MongoDB.DBName)
	pRepo := repo.NewPermissionRepository(db)
	rRepo := repo.NewRoleRepository(db)

	// 1. Seed Permissions
	var allPermSlugs []string
	for _, p := range defaultPermissions {
		allPermSlugs = append(allPermSlugs, p.Slug)
		existing, _ := pRepo.FindBySlug(ctx, p.Slug)
		if existing == nil {
			p.ID = bson.NewObjectID().Hex()
			p.CreatedAt = time.Now()
			p.UpdatedAt = time.Now()
			if err := pRepo.Create(ctx, &p); err != nil {
				global.Logger.Error("Failed to seed permission", zap.String("slug", p.Slug), zap.Error(err))
			} else {
				global.Logger.Info("Seeded permission", zap.String("slug", p.Slug))
			}
		}
	}

	// 2. Seed Super Admin Role (All Permissions)
	// Actually Super Admin bypasses checks in middleware, but good to have explicit perms too or just *
	// Middleware check: "if role.Slug == 'super_admin' { hasPermission = true }"
	// So permissions list for super_admin is optional but let's assign all for clarity if needed.
	// But let's simplify and just ensure role exists.

	// 2. Seed Super Admin Role (All Permissions)
	// Check if role "super_admin" exists
	// We use FindWithCursor with filter to check existence since FindBySlug isn't available/used here.
	var saRole *model.Role

	// We pass nil for opts as we just want check existence, first one found is fine.
	roles, err := rRepo.FindWithCursor(ctx, bson.M{"slug": RoleSuperAdmin}, nil)
	if err != nil {
		global.Logger.Error("Failed to check Super Admin role", zap.Error(err))
		return
	}

	if len(roles) > 0 {
		saRole = &roles[0]
	}

	if saRole == nil {
		newRole := &model.Role{
			ID:          bson.NewObjectID().Hex(),
			Name:        "Super Admin",
			Slug:        RoleSuperAdmin,
			Description: "System Super Administrator",
			Permissions: allPermSlugs, // Give all default perms
			IsSystem:    true,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		if err := rRepo.Create(ctx, newRole); err != nil {
			global.Logger.Error("Failed to seed Super Admin role", zap.Error(err))
		} else {
			global.Logger.Info("Seeded Super Admin role")
		}
	} else {
		// Update permissions of Super Admin to include all new defaults?
		// Optional, but good practice.
		updateUpdate := false
		currentPerms := make(map[string]bool)
		for _, p := range saRole.Permissions {
			currentPerms[p] = true
		}

		for _, slug := range allPermSlugs {
			if !currentPerms[slug] {
				saRole.Permissions = append(saRole.Permissions, slug)
				updateUpdate = true
			}
		}

		if updateUpdate {
			saRole.UpdatedAt = time.Now()
			_ = rRepo.Update(ctx, saRole)
			global.Logger.Info("Updated Super Admin role permissions")
		}
	}

	// 3. Seed Moderator Role (Example)
	// Just Ensure it exists with empty perms if not there
	rolesMod, _ := rRepo.FindWithCursor(ctx, bson.M{"slug": RoleModerator}, nil)
	if len(rolesMod) == 0 {
		modRole := &model.Role{
			ID:          bson.NewObjectID().Hex(),
			Name:        "Moderator",
			Slug:        RoleModerator,
			Description: "Content Moderator",
			Permissions: []string{"reels.approve", "reels.reject", "users.manage"},
			IsSystem:    true,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		if err := rRepo.Create(ctx, modRole); err != nil {
			global.Logger.Error("Failed to seed Moderator role", zap.Error(err))
		} else {
			global.Logger.Info("Seeded Moderator role")
		}
	}
}
