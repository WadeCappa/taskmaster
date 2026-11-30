package tasks

import (
	"math"
	"sort"
	"time"

	"github.com/WadeCappa/taskmaster/internal/model"
	taskspb "github.com/WadeCappa/taskmaster/pkg/go/tasks/v1"
)

type scoredTask struct {
	task  task
	score float64
}

func sortTasks(tasks []task, sortBy taskspb.SortBy, now time.Time) []task {
	switch sortBy {
	case taskspb.SortBy_SORT_BY_PRIORITY:
		sort.SliceStable(tasks, func(i, j int) bool {
			return tasks[i].priority < tasks[j].priority
		})
	case taskspb.SortBy_SORT_BY_COST:
		sort.SliceStable(tasks, func(i, j int) bool {
			return tasks[i].costMinutes < tasks[j].costMinutes
		})
	case taskspb.SortBy_SORT_BY_SCORE:
		scores := scoreTasks(tasks, now)
		paired := make([]scoredTask, len(tasks))
		for idx, t := range tasks {
			paired[idx] = scoredTask{task: t, score: scores[idx]}
		}
		sort.SliceStable(paired, func(i, j int) bool {
			return paired[i].score > paired[j].score
		})
		for idx, p := range paired {
			tasks[idx] = p.task
		}
	default:
		sort.SliceStable(tasks, func(i, j int) bool {
			return tasks[i].createdTime.Before(tasks[j].createdTime)
		})
	}
	return tasks
}

// urgencyWeight inverts the priority scale (0=most urgent, 3=least urgent)
// into a weight where a higher number means more urgent.
func urgencyWeight(t task) float64 {
	return float64(model.MaxPriority - t.priority)
}

// scoreTasks ports the scoring heuristic from the original taskman-server
// implementation (lib/logic/sort.ex): each task's score combines how close
// its deadline is with its priority normalized against the whole set being
// sorted, so a high priority alone can't drown out an approaching deadline.
func scoreTasks(tasks []task, now time.Time) []float64 {
	totalWeight := 1.0
	for _, t := range tasks {
		totalWeight += urgencyWeight(t)
	}

	scores := make([]float64, len(tasks))
	for idx, t := range tasks {
		cost := float64(t.costMinutes)
		weight := urgencyWeight(t)

		deadlineTerm := 0.0
		if deadline, exists := t.deadline.Unwrap(); exists {
			minutesUntilDeadline := deadline.Sub(now).Minutes()
			deadlineTerm = cost / math.Max(minutesUntilDeadline, 1)
		}

		priorityTerm := math.Sqrt(weight*weight/totalWeight) / cost
		scores[idx] = deadlineTerm + priorityTerm
	}
	return scores
}
