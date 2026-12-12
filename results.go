package main

import "sort"

// ExerciseResult is one completed exercise run, as persisted in the results
// table. CompletedAt is Unix milliseconds.
type ExerciseResult struct {
	ID           int64   `json:"id"`
	LessonID     string  `json:"lessonId"`
	CompletedAt  int64   `json:"completedAt"`
	AccuracyPct  float64 `json:"accuracyPct"`
	WPM          int     `json:"wpm"`
	ErrorCount   int     `json:"errorCount"`
	CorrectCount int     `json:"correctCount"`
	TotalCount   int     `json:"totalCount"`
	ElapsedMs    int64   `json:"elapsedMs"`
}

// LessonBest is the best result for one lesson: the highest-WPM run.
type LessonBest struct {
	LessonID    string  `json:"lessonId"`
	WPM         int     `json:"wpm"`
	AccuracyPct float64 `json:"accuracyPct"`
	CompletedAt int64   `json:"completedAt"`
}

// RecordResult persists one completed exercise run.
func (s *Store) RecordResult(r ExerciseResult) error {
	_, err := s.db.Exec(
		`INSERT INTO results
			(lesson_id, completed_at, accuracy_pct, wpm, error_count, correct_count, total_count, elapsed_ms)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		r.LessonID, r.CompletedAt, r.AccuracyPct, r.WPM,
		r.ErrorCount, r.CorrectCount, r.TotalCount, r.ElapsedMs,
	)
	return err
}

// ClearResults deletes every recorded exercise run. Personal bests are
// derived from this table, so they are cleared with it.
func (s *Store) ClearResults() error {
	_, err := s.db.Exec(`DELETE FROM results`)
	return err
}

// BestResults returns the best (highest-WPM) result per lesson that has at
// least one recorded result. Ties on WPM resolve to the latest run. The
// dataset is tiny, so the reduction happens in Go rather than in SQL.
func (s *Store) BestResults() ([]LessonBest, error) {
	rows, err := s.db.Query(
		`SELECT lesson_id, wpm, accuracy_pct, completed_at FROM results ORDER BY completed_at ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	best := map[string]LessonBest{}
	for rows.Next() {
		var b LessonBest
		if err := rows.Scan(&b.LessonID, &b.WPM, &b.AccuracyPct, &b.CompletedAt); err != nil {
			return nil, err
		}
		current, ok := best[b.LessonID]
		if !ok || b.WPM > current.WPM || (b.WPM == current.WPM && b.CompletedAt >= current.CompletedAt) {
			best[b.LessonID] = b
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]LessonBest, 0, len(best))
	for _, b := range best {
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].LessonID < out[j].LessonID })
	return out, nil
}

// RecentResults returns up to limit results, most recent first.
func (s *Store) RecentResults(limit int) ([]ExerciseResult, error) {
	rows, err := s.db.Query(
		`SELECT id, lesson_id, completed_at, accuracy_pct, wpm, error_count, correct_count, total_count, elapsed_ms
		 FROM results ORDER BY completed_at DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ExerciseResult
	for rows.Next() {
		var r ExerciseResult
		if err := rows.Scan(
			&r.ID, &r.LessonID, &r.CompletedAt, &r.AccuracyPct, &r.WPM,
			&r.ErrorCount, &r.CorrectCount, &r.TotalCount, &r.ElapsedMs,
		); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
