// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package models

import (
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBlockedFilter(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	u := &user.User{ID: 1}
	project, err := GetProjectSimpleByID(s, 1)
	require.NoError(t, err)

	t.Run("blocked = true returns only tasks blocked by incomplete tasks", func(t *testing.T) {
		filters, err := getTaskFiltersFromFilterString("blocked = true", "UTC")
		require.NoError(t, err)

		tasks, _, _, err := getRawTasksForProjects(s, []*Project{project}, u, &taskSearchOptions{
			parsedFilters: filters,
		})
		require.NoError(t, err)

		taskIDs := make([]int64, 0, len(tasks))
		for _, task := range tasks {
			taskIDs = append(taskIDs, task.ID)
		}

		// Task 3 is blocked by task 1 (task 1 is NOT done) → should be in results
		assert.Contains(t, taskIDs, int64(3))
		// Task 4 is blocked by task 2 (task 2 IS done) → should NOT be in results
		assert.NotContains(t, taskIDs, int64(4))
	})

	t.Run("blocked = false excludes tasks blocked by incomplete tasks", func(t *testing.T) {
		filters, err := getTaskFiltersFromFilterString("blocked = false", "UTC")
		require.NoError(t, err)

		tasks, _, _, err := getRawTasksForProjects(s, []*Project{project}, u, &taskSearchOptions{
			parsedFilters: filters,
		})
		require.NoError(t, err)

		taskIDs := make([]int64, 0, len(tasks))
		for _, task := range tasks {
			taskIDs = append(taskIDs, task.ID)
		}

		// Task 3 is blocked by an incomplete task → should NOT be in results
		assert.NotContains(t, taskIDs, int64(3))
		// Task 4 is blocked by a done task → should be in results
		assert.Contains(t, taskIDs, int64(4))
	})

	t.Run("blocked != true is equivalent to blocked = false", func(t *testing.T) {
		filters, err := getTaskFiltersFromFilterString("blocked != true", "UTC")
		require.NoError(t, err)

		tasks, _, _, err := getRawTasksForProjects(s, []*Project{project}, u, &taskSearchOptions{
			parsedFilters: filters,
		})
		require.NoError(t, err)

		taskIDs := make([]int64, 0, len(tasks))
		for _, task := range tasks {
			taskIDs = append(taskIDs, task.ID)
		}

		assert.NotContains(t, taskIDs, int64(3))
		assert.Contains(t, taskIDs, int64(4))
	})

	t.Run("invalid comparator returns error", func(t *testing.T) {
		filters, err := getTaskFiltersFromFilterString("blocked > true", "UTC")
		require.NoError(t, err)

		_, _, _, err = getRawTasksForProjects(s, []*Project{project}, u, &taskSearchOptions{
			parsedFilters: filters,
		})
		require.Error(t, err)
	})
}

func TestKanbanViewBucketFiltering(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	view, err := GetProjectViewByID(s, 4)
	require.NoError(t, err)

	project, err := GetProjectSimpleByID(s, view.ProjectID)
	require.NoError(t, err)

	buckets, err := GetTasksInBucketsForView(s, view, []*Project{project}, &taskSearchOptions{}, &user.User{ID: 1})
	require.NoError(t, err)

	taskBuckets := map[int64][]int64{}
	for _, b := range buckets {
		for _, tsk := range b.Tasks {
			taskBuckets[tsk.ID] = append(taskBuckets[tsk.ID], b.ID)
		}
	}

	for tid, bs := range taskBuckets {
		assert.Lenf(t, bs, 1, "task %d appears in multiple buckets: %v", tid, bs)
	}

	for _, id := range []int64{40, 41, 42, 43, 44, 45, 46} {
		assert.NotContains(t, taskBuckets, id)
	}
}
