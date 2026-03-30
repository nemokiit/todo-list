package save

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"todolist/internal/lib/api/response"
	"todolist/internal/lib/logger/sl"
	"todolist/internal/storage"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"
)

type Request struct {
	Title string `json:"title" validate:"required,max=255"`
}

type Response struct {
	response.Response
	ID int64 `json:"id,omitempty"`
}

type TaskSaver interface {
	AddTask(ctx context.Context, title string) (int64, error)
}

func New(log *slog.Logger, taskSaver TaskSaver) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.task.save.New"

		log = log.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		var req Request

		err := render.DecodeJSON(r.Body, &req)
		if errors.Is(err, io.EOF) {
			log.Error("request body is empty")

			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, response.Error("empty request"))
			return
		}
		if err != nil {
			log.Error("failed to decode request body", sl.Err(err))

			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, response.Error("failed to decode request"))
			return
		}

		log.Info("request body decoded", slog.Any("req", req))

		validate := validator.New()
		if err = validate.Struct(req); err != nil {
			log.Error("invalid request", sl.Err(err))

			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, response.Error("invalid request"))
			return
		}

		id, err := taskSaver.AddTask(r.Context(), req.Title)
		if errors.Is(err, storage.ErrTaskExists) {
			log.Info("task already exists", slog.String("task", req.Title))

			render.Status(r, http.StatusConflict)
			render.JSON(w, r, response.Error("task already exists"))
			return
		}
		if err != nil {
			log.Error("failed to add task", sl.Err(err))

			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to add task"))
			return
		}

		log.Info("task added", slog.Int64("ID", id))
		render.Status(r, http.StatusCreated)
		render.JSON(w, r, Response{
			Response: response.OK(),
			ID:       id,
		})
	}
}
