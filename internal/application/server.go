package application

import (
	"context"
	"errors"
	"strings"
	"time"

	domain "github.com/MomoPi-Dark/boilerplate/internal/domain/users"
	"github.com/MomoPi-Dark/boilerplate/internal/usecase"
	"github.com/MomoPi-Dark/boilerplate/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

func NewServer(opt *APIOptions) *fiber.App {
	app := fiber.New(fiber.Config{
		Prefork:       false,
		CaseSensitive: true,
		StrictRouting: true,
		AppName:       "MomoPi-Dark Boilerplate Server",
		ReadTimeout:   time.Second * 10,
		WriteTimeout:  time.Second * 10,
		IdleTimeout:   time.Second * 60,
	})

	log = log.WithPrefix(
		"server",
	)

	createRouter(app, opt)

	host := opt.Cfg.HTTP.Host
	port := opt.Cfg.HTTP.Port

	go func() {
		for {
			addr := utils.GetAddress(host, port)

			log.With(
				map[string]any{
					"address": addr.String(),
				},
			).Infof("Server is running")

			if err := app.Listen(addr.String()); err != nil {
				if strings.Contains(err.Error(), "listen tcp") {
					log.Errorf("Port %d is already used. Trying %d port for 2 seconds...", port, port+1)
					port++
					time.Sleep(2 * time.Second)
				} else {
					log.Fatal(err, "Failed to start server")
				}
			} else {
				break
			}
		}
	}()

	return app
}

func createRouter(app *fiber.App, opt *APIOptions) {
	// Serve static files from public directory
	app.Static("/", "./public")

	versionRouter := app.Group("/v1")

	// Health Check Endpoint
	versionRouter.Get("/health", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status":  "ok",
			"message": "Server is healthy",
		})
	})

	// Auth routes
	authRouter := versionRouter.Group("/auth")
	authUseCase := opt.AuthUseCase

	authRouter.Post("/signin", func(c *fiber.Ctx) error {
		if authUseCase == nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "internal server error",
				"error":   "internal error",
			})
		}

		var payload domain.LoginRequest
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "invalid request body",
				"error":   "invalid request body",
			})
		}

		ctx := c.UserContext()
		if ctx == nil {
			ctx = c.Context()
		}

		result, err := authUseCase.Login(ctx, payload)
		if err != nil {
			return respondUsecaseError(c, err)
		}

		return c.JSON(fiber.Map{
			"data": result,
		})
	})

	authRouter.Post("/signout", func(c *fiber.Ctx) error {
		if authUseCase == nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "internal server error",
				"error":   "internal error",
			})
		}

		var payload domain.LogoutRequest
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "invalid request body",
				"error":   "invalid request body",
			})
		}

		ctx := c.UserContext()
		if ctx == nil {
			ctx = c.Context()
		}

		if err := authUseCase.Logout(ctx, payload); err != nil {
			return respondUsecaseError(c, err)
		}

		return c.JSON(fiber.Map{
			"message": "logged out successfully",
		})
	})

	// User routes
	userRouter := versionRouter.Group("/users")
	userUseCase := opt.UserUseCase

	// CRUD Endpoints
	userRouter.Post("/create", func(c *fiber.Ctx) error {
		if userUseCase == nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "internal server error",
				"error":   "internal error",
			})
		}

		var payload domain.UserCreate
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "invalid request body",
				"error":   "invalid request body",
			})
		}

		ctx := c.UserContext()
		if ctx == nil {
			ctx = c.Context()
		}

		if err := userUseCase.CreateUser(ctx, payload); err != nil {
			return respondUsecaseError(c, err)
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"message": "user created",
		})
	})
	userRouter.Put("/update/:id", func(c *fiber.Ctx) error {
		if userUseCase == nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "internal server error",
				"error":   "internal error",
			})
		}

		id := strings.TrimSpace(c.Params("id"))
		if id == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "invalid user id",
				"error":   "invalid user id",
			})
		}

		var payload domain.UserUpdate
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "invalid request body",
				"error":   "invalid request body",
			})
		}
		payload.ID = domain.UserID(id)

		ctx := c.UserContext()
		if ctx == nil {
			ctx = c.Context()
		}

		if err := userUseCase.UpdateUser(ctx, payload); err != nil {
			return respondUsecaseError(c, err)
		}

		return c.JSON(fiber.Map{
			"message": "user updated",
		})
	})
	userRouter.Delete("/delete/:id", func(c *fiber.Ctx) error {
		if userUseCase == nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": domain.ErrInternalServer,
				"error":   domain.ErrInternalServer,
			})
		}

		id := strings.TrimSpace(c.Params("id"))
		if id == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "invalid user id",
				"error":   "invalid user id",
			})
		}

		ctx := c.UserContext()
		if ctx == nil {
			ctx = context.Background()
		}

		if err := userUseCase.DeleteUser(ctx, domain.UserID(id)); err != nil {
			return respondUsecaseError(c, err)
		}

		return c.JSON(fiber.Map{
			"message": "user deleted",
		})
	})

	// Read Endpoints
	userRouter.Get("/list", func(c *fiber.Ctx) error {
		if userUseCase == nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "internal server error",
				"error":   "internal error",
			})
		}

		ctx := c.UserContext()
		if ctx == nil {
			ctx = c.Context()
		}

		users, err := userUseCase.ListUsers(ctx)
		if err != nil {
			return respondUsecaseError(c, err)
		}

		return c.JSON(fiber.Map{
			"data": users,
		})
	})

	userRouter.Get("/get/:id", func(c *fiber.Ctx) error {
		if userUseCase == nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "internal server error",
				"error":   "internal error",
			})
		}

		id := strings.TrimSpace(c.Params("id"))
		if id == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "invalid user id",
				"error":   "invalid user id",
			})
		}

		ctx := c.UserContext()
		if ctx == nil {
			ctx = c.Context()
		}

		user, err := userUseCase.GetUserByID(ctx, domain.UserID(id))
		if err != nil {
			return respondUsecaseError(c, err)
		}

		return c.JSON(fiber.Map{
			"data": user,
		})
	})
}

func respondUsecaseError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, usecase.ErrValidation):
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": domain.ErrValidation,
			"error":   domain.ErrValidation,
		})
	case errors.Is(err, usecase.ErrConflict):
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"message": domain.ErrConflict,
			"error":   domain.ErrConflict,
		})
	case errors.Is(err, usecase.ErrNotFound):
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": domain.ErrNotFound,
			"error":   domain.ErrNotFound,
		})
	case errors.Is(err, usecase.ErrUnauthorized):
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"message": domain.ErrUnauthorized,
			"error":   domain.ErrUnauthorized,
		})
	case errors.Is(err, usecase.ErrNotImplemented):
		return c.Status(fiber.StatusNotImplemented).JSON(fiber.Map{
			"message": domain.ErrNotImplemented,
			"error":   domain.ErrNotImplemented,
		})
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": domain.ErrInternalServer,
			"error":   domain.ErrInternalServer,
		})
	}
}
