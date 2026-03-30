package update

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"todolist/internal/lib/api/response"
	"todolist/internal/lib/logger/sl"
	"todolist/internal/storage"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

type Response struct {
	response.Response
}

type TaskUpdater interface {
	UpdateTask(ctx context.Context, id int64) error
}

func New(log *slog.Logger, taskUpdater TaskUpdater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.task.update.New"

		log = log.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		strId := chi.URLParam(r, "id")
		id, err := strconv.ParseInt(strId, 10, 64)
		if err != nil {
			log.Error("failed to parse task id", sl.Err(err))

			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, response.Error("invalid id format"))
			return
		}

		err = taskUpdater.UpdateTask(r.Context(), id)
		if errors.Is(err, storage.ErrTaskNotFound) {
			log.Error("task not found", slog.Int64("ID", id))

			render.Status(r, http.StatusNotFound)
			render.JSON(w, r, response.Error("task not found"))
			return
		}
		if err != nil {
			log.Error("failed to update task", sl.Err(err))

			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to update task"))
			return
		}

		log.Info("task updated", slog.Int64("ID", id))
		render.JSON(w, r, Response{
			Response: response.OK(),
		})
	}
}
