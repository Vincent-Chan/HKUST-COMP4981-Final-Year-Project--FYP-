package authn

import "github.com/2024-25-FYP-DES6/simulated-backend/internal/util"

func (ac *AuthnController) RegisterRoutes(group util.Group) {
	ac.Group = group.Group("/auth")

	ac.Group.GET("/login", ac.HandleLoginRequest)     // TASK-137
	ac.Group.GET("/callback", ac.HandleOAuthCallback) // TASK-138
}
