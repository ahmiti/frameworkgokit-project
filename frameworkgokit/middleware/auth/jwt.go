package auth

import (
    "context"
    "strings"

    "github.com/gofiber/fiber/v2"
    "github.com/golang-jwt/jwt/v5"
)

// Principal contains the authenticated user information
type Principal struct {
    UserID string
    Issuer string
    Scopes []string
    Claims map[string]interface{}
}

// Config holds the JWT authentication configuration
type Config struct {
    SecretKey string
    Audience  string
    Issuer    string
}

// JWTMiddleware creates a JWT authentication middleware
func JWTMiddleware(cfg Config) fiber.Handler {
    return func(c *fiber.Ctx) error {
        authHeader := c.Get("Authorization")
        if authHeader == "" {
            return c.Status(401).JSON(fiber.Map{
                "error": fiber.Map{
                    "code":    "unauthorized",
                    "message": "missing authorization header",
                },
            })
        }

        parts := strings.Split(authHeader, " ")
        if len(parts) != 2 || parts[0] != "Bearer" {
            return c.Status(401).JSON(fiber.Map{
                "error": fiber.Map{
                    "code":    "unauthorized",
                    "message": "invalid authorization header format",
                },
            })
        }

        token := parts[1]
        parsed, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
            if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
                return nil, jwt.ErrSignatureInvalid
            }
            return []byte(cfg.SecretKey), nil
        })

        if err != nil || !parsed.Valid {
            return c.Status(401).JSON(fiber.Map{
                "error": fiber.Map{
                    "code":    "unauthorized",
                    "message": "invalid token",
                },
            })
        }

        claims := parsed.Claims.(jwt.MapClaims)
        principal := &Principal{
            UserID: claims["sub"].(string),
            Issuer: claims["iss"].(string),
            Claims: claims,
        }

        c.Locals("principal", principal)
        return c.Next()
    }
}

// GetPrincipal retrieves the authenticated principal from the request context
func GetPrincipal(c *fiber.Ctx) *Principal {
    if p := c.Locals("principal"); p != nil {
        return p.(*Principal)
    }
    return nil
}

// ContextWithPrincipal adds a principal to a context
func ContextWithPrincipal(ctx context.Context, p *Principal) context.Context {
    return context.WithValue(ctx, principalKey{}, p)
}

type principalKey struct{}

// PrincipalFromContext retrieves a principal from a context
func PrincipalFromContext(ctx context.Context) *Principal {
    if p := ctx.Value(principalKey{}); p != nil {
        return p.(*Principal)
    }
    return nil
}
