package getall

import (
	"context"
	"log/slog"
	"net/http"
	"todolist/internal/lib/api/response"
	"todolist/internal/lib/logger/sl"
	"todolist/internal/storage"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

type Response struct {
	response.Response
	Tasks []storage.Task `json:"tasks"`
}

type TaskGetter interface {
	GetTasks(ctx context.Context) ([]storage.Task, error)
}

func New(log *slog.Logger, taskGetter TaskGetter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.task.getall.New"

		log = log.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		tasks, err := taskGetter.GetTasks(r.Context())
		if err != nil {
			log.Error("failed to get tasks", sl.Err(err))

			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, response.Error("failed to get tasks"))
			return
		}

		log.Info("tasks received")
		render.JSON(w, r, Response{
			Response: response.OK(),
			Tasks:    tasks,
		})
	}
}
