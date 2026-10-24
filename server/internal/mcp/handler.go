// Package mcp handler — registers application-specific MCP resources and tools.
// Resources expose training data for AI models to read; tools let AI models file
// reports (optionally rewriting the training schedule), create goals and label workouts.
package mcp

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/tesfayecf/agon/server/internal/activities"
	"github.com/tesfayecf/agon/server/internal/planning"
	"github.com/tesfayecf/agon/server/internal/report"
	"github.com/tesfayecf/agon/server/internal/storage"
)

// ResourceProvider resolves MCP resource URIs and returns contents.
type ResourceProvider interface {
	List(ctx context.Context) []MCPResource
	Read(ctx context.Context, uri string) (string, error)
}

// ToolProvider provides MCP tool definitions and handles tool calls.
type ToolProvider interface {
	List(ctx context.Context) []MCPTool
	Call(ctx context.Context, name string, argsJSON string) ([]MCPToolContentPart, error)
}

// --- Tool argument structs (decoded from JSON) ---

type CreateGoalArgs struct {
	Type         string  `json:"type"`
	TargetMeters float64 `json:"targetMeters"`
}

type SetActivityWorkoutArgs struct {
	ActivityID  string                `json:"activityId"`
	WorkoutType string                `json:"workoutType"`
	Intervals   []activities.Interval `json:"intervals,omitempty"`
}

// --- AgonResourceProvider ---

type AgonResourceProvider struct {
	db    *sql.DB
	store storage.Storage
}

func NewAgonResourceProvider(db *sql.DB, store storage.Storage) *AgonResourceProvider {
	return &AgonResourceProvider{db: db, store: store}
}

func (p *AgonResourceProvider) List(ctx context.Context) []MCPResource {
	resources := []MCPResource{
		MCPResource{URI: "agon://activities", Name: "Training Sessions", Description: "List of all uploaded training sessions with summary metrics", MIMEType: "application/json"},
		MCPResource{URI: "agon://analytics/summary", Name: "Analytics Summary", Description: "Dashboard-style aggregated analytics: totals, trends, personal bests, goals progress", MIMEType: "application/json"},
		MCPResource{URI: "agon://analytics/weekly-trend", Name: "Weekly Distance Trend", Description: "Weekly training volume trend for the last 12 weeks", MIMEType: "application/json"},
		MCPResource{URI: "agon://analytics/monthly-trend", Name: "Monthly Distance Trend", Description: "Monthly training volume trend for the last 12 months", MIMEType: "application/json"},
		MCPResource{URI: "agon://analytics/personal-bests", Name: "Personal Bests", Description: "Personal best performances by distance", MIMEType: "application/json"},
		MCPResource{URI: "agon://goals", Name: "Training Goals", Description: "Active training goals with current progress", MIMEType: "application/json"},
		MCPResource{URI: "agon://schedule/planned", Name: "Training Schedule", Description: "The training schedule: every planned session on the calendar, added by hand or by a report (reportId). Optional ?from=YYYY-MM-DD&to=YYYY-MM-DD; read it before changing the schedule with create_report.", MIMEType: "application/json"},
		MCPResource{URI: "agon://reports", Name: "AI Reports", Description: "Earlier AI reports (analyses of progress and state), newest first, with the schedule window each one rewrote", MIMEType: "application/json"},
		MCPResource{URI: "agon://activities/{id}", Name: "Training Session Detail", Description: "Detailed records for a specific training session by ID", MIMEType: "application/json"},
		MCPResource{URI: "agon://activities/{id}/workout", Name: "Training Workout", Description: "Workout type and interval segments (with derived time range, distance, pace and heart rate) of a training, without the track records", MIMEType: "application/json"},
		MCPResource{URI: "agon://reports/{id}", Name: "Report Detail", Description: "One AI report with its full Markdown body and the sessions it scheduled that are still on the calendar", MIMEType: "application/json"},
	}
	return resources
}

func (p *AgonResourceProvider) Read(ctx context.Context, uri string) (string, error) {
	uriPath := uri
	queryParams := make(map[string]string)
	if qIdx := strings.Index(uri, "?"); qIdx >= 0 {
		uriPath = uri[:qIdx]
		qs := uri[qIdx+1:]
		for _, pair := range strings.Split(qs, "&") {
			if eqIdx := strings.Index(pair, "="); eqIdx >= 0 {
				key := pair[:eqIdx]
				val := pair[eqIdx+1:]
				if key != "" && val != "" {
					queryParams[key] = val
				}
			}
		}
	}

	switch uriPath {
	case "agon://activities":
		return p.readActivities(ctx)
	case "agon://analytics/summary":
		return p.readAnalyticsSummary(ctx)
	case "agon://analytics/weekly-trend":
		weeks := 12
		if w := queryParams["weeks"]; w != "" {
			if parsed, err := strconv.Atoi(w); err == nil && parsed > 0 {
				weeks = parsed
			}
		}
		return p.readWeeklyTrend(ctx, weeks)
	case "agon://analytics/monthly-trend":
		months := 12
		if m := queryParams["months"]; m != "" {
			if parsed, err := strconv.Atoi(m); err == nil && parsed > 0 {
				months = parsed
			}
		}
		return p.readMonthlyTrend(ctx, months)
	case "agon://analytics/personal-bests":
		return p.readPersonalBests(ctx)
	case "agon://goals":
		return p.readGoals(ctx)
	case "agon://schedule/planned":
		return p.readPlannedSessions(ctx, queryParams["from"], queryParams["to"])
	case "agon://reports":
		return p.readReports(ctx)
	default:
		if strings.HasPrefix(uriPath, "agon://activities/") {
			id := strings.TrimPrefix(uriPath, "agon://activities/")
			if workoutID, ok := strings.CutSuffix(id, "/workout"); ok && workoutID != "" {
				return p.readActivityWorkout(ctx, workoutID)
			}
			if id != "" {
				return p.readActivity(ctx, id)
			}
		}
		if id, ok := strings.CutPrefix(uriPath, "agon://reports/"); ok && id != "" {
			return p.readReport(ctx, id)
		}
		return "", fmt.Errorf("resource not found: %s", uri)
	}
}

func (p *AgonResourceProvider) readActivities(ctx context.Context) (string, error) {
	records, err := activities.ListFileRecords(ctx, p.db)
	if err != nil {
		return "", fmt.Errorf("list activities: %w", err)
	}
	type ActivitySummary struct {
		ID              string  `json:"id"`
		Name            string  `json:"name"`
		Date            string  `json:"date"`
		Type            string  `json:"type"`
		DistanceMeters  float64 `json:"distanceMeters"`
		DurationSeconds float64 `json:"durationSeconds"`
		AvgHeartRate    float64 `json:"avgHeartRate"`
		ElevationGain   float64 `json:"elevationGain"`
		Tags            string  `json:"tags"`
		WorkoutType     string  `json:"workoutType,omitempty"`
		WorkIntervals   int     `json:"workIntervals,omitempty"`
	}
	summaries := make([]ActivitySummary, 0, len(records))
	for _, r := range records {
		if r.Status == "success" {
			summaries = append(summaries, ActivitySummary{
				ID:              r.ID,
				Name:            r.Name,
				Date:            r.ActivityDate,
				Type:            r.FileType,
				DistanceMeters:  r.DistanceMeters,
				DurationSeconds: r.DurationSeconds,
				AvgHeartRate:    r.AvgHeartRate,
				ElevationGain:   r.ElevationGain,
				Tags:            r.Tags,
				WorkoutType:     r.WorkoutType,
				WorkIntervals:   countWork(r.Intervals),
			})
		}
	}
	buf := strings.Builder{}
	_ = json.NewEncoder(&buf).Encode(map[string]any{
		"count":      len(summaries),
		"activities": summaries,
	})
	return buf.String(), nil
}

func (p *AgonResourceProvider) readActivity(ctx context.Context, id string) (string, error) {
	rec, err := activities.GetFileRecord(ctx, p.db, id)
	if err != nil {
		return "", fmt.Errorf("activity not found: %w", err)
	}
	if p.store == nil {
		buf := strings.Builder{}
		_ = json.NewEncoder(&buf).Encode(rec)
		return buf.String(), nil
	}
	payload, err := p.store.Get(ctx, rec.S3Key)
	if err != nil {
		return "", fmt.Errorf("read activity payload: %w", err)
	}
	parsed, parseErr := activities.ParseUploadFile(rec.Filename, payload)
	if parseErr != nil {
		return fmt.Sprintf(`{"id":"%s","filename":"%s","status":"error","error":"%s"}`, rec.ID, rec.Filename, parseErr.Error()), nil
	}
	parsed.ID = rec.ID
	parsed.Name = rec.Name
	parsed.Description = rec.Description
	parsed.Tags = rec.Tags
	parsed.WorkoutType = rec.WorkoutType
	parsed.Intervals = rec.Intervals
	buf := strings.Builder{}
	_ = json.NewEncoder(&buf).Encode(parsed)
	return buf.String(), nil
}

func (p *AgonResourceProvider) readActivityWorkout(ctx context.Context, id string) (string, error) {
	rec, err := activities.GetFileRecord(ctx, p.db, id)
	if err != nil {
		return "", fmt.Errorf("activity not found: %w", err)
	}
	buf := strings.Builder{}
	_ = json.NewEncoder(&buf).Encode(map[string]any{
		"id":          rec.ID,
		"name":        rec.Name,
		"workoutType": rec.WorkoutType,
		"intervals":   rec.Intervals,
	})
	return buf.String(), nil
}

func (p *AgonResourceProvider) readAnalyticsSummary(ctx context.Context) (string, error) {
	records, err := activities.ListFileRecords(ctx, p.db)
	if err != nil {
		return "", fmt.Errorf("list records: %w", err)
	}
	now := time.Now()
	wd, _ := activities.CurrentWeekDistance(records, now)
	md, _ := activities.CurrentMonthDistance(records, now)
	buf := strings.Builder{}
	_ = json.NewEncoder(&buf).Encode(map[string]any{
		"totalDistance":   activities.TotalDistance(records),
		"totalDuration":   activities.TotalDuration(records),
		"trainingCount":   len(records),
		"weeklyDistance":  wd,
		"monthlyDistance": md,
		"weeklyTrend":     activities.WeeklyTrend(records, 8, now),
		"monthlyTrend":    activities.MonthlyTrend(records, 6, now),
		"paceTrend":       activities.PaceTrend(records, 8, now),
		"heartRateTrend":  activities.HeartRateTrend(records, 8, now),
		"personalBests":   activities.PersonalBests(records),
		"trainingLoad":    activities.ComputeTrainingLoad(records, now),
	})
	return buf.String(), nil
}

func (p *AgonResourceProvider) readWeeklyTrend(ctx context.Context, weeks int) (string, error) {
	records, err := activities.ListFileRecords(ctx, p.db)
	if err != nil {
		return "", fmt.Errorf("list records: %w", err)
	}
	buf := strings.Builder{}
	_ = json.NewEncoder(&buf).Encode(activities.WeeklyTrend(records, weeks, time.Now()))
	return buf.String(), nil
}

func (p *AgonResourceProvider) readMonthlyTrend(ctx context.Context, months int) (string, error) {
	records, err := activities.ListFileRecords(ctx, p.db)
	if err != nil {
		return "", fmt.Errorf("list records: %w", err)
	}
	buf := strings.Builder{}
	_ = json.NewEncoder(&buf).Encode(activities.MonthlyTrend(records, months, time.Now()))
	return buf.String(), nil
}

func (p *AgonResourceProvider) readPersonalBests(ctx context.Context) (string, error) {
	records, err := activities.ListFileRecords(ctx, p.db)
	if err != nil {
		return "", fmt.Errorf("list records: %w", err)
	}
	buf := strings.Builder{}
	_ = json.NewEncoder(&buf).Encode(activities.PersonalBests(records))
	return buf.String(), nil
}

func (p *AgonResourceProvider) readGoals(ctx context.Context) (string, error) {
	if p.db == nil {
		return "[]", nil
	}
	goals, err := planning.ListGoals(ctx, p.db)
	if err != nil {
		return "", fmt.Errorf("list goals: %w", err)
	}
	records, _ := activities.ListFileRecords(ctx, p.db)
	result := make([]map[string]any, 0, len(goals))
	for _, g := range goals {
		var achieved float64
		switch g.Type {
		case planning.GoalTypeMonthlyDistance:
			achieved, _ = activities.CurrentMonthDistance(records, time.Now())
		default:
			achieved, _ = activities.CurrentWeekDistance(records, time.Now())
		}
		result = append(result, map[string]any{
			"id":              g.ID,
			"type":            g.Type,
			"targetMeters":    g.TargetMeters,
			"achievedMeters":  achieved,
			"active":          g.Active,
			"percentComplete": achieved / g.TargetMeters * 100,
		})
	}
	buf := strings.Builder{}
	_ = json.NewEncoder(&buf).Encode(result)
	return buf.String(), nil
}

func (p *AgonResourceProvider) readPlannedSessions(ctx context.Context, from, to string) (string, error) {
	if p.db == nil {
		return "[]", nil
	}
	if from == "" {
		from = "2000-01-01"
	}
	if to == "" {
		to = "9999-12-31"
	}
	sessions, err := planning.ListPlannedSessionsInRange(ctx, p.db, from, to)
	if err != nil {
		return "", fmt.Errorf("list planned sessions: %w", err)
	}
	buf := strings.Builder{}
	_ = json.NewEncoder(&buf).Encode(map[string]any{
		"today":    report.Today(),
		"sessions": sessions,
	})
	return buf.String(), nil
}

func (p *AgonResourceProvider) readReports(ctx context.Context) (string, error) {
	reports, err := report.List(ctx, p.db)
	if err != nil {
		return "", err
	}
	buf := strings.Builder{}
	_ = json.NewEncoder(&buf).Encode(reports)
	return buf.String(), nil
}

func (p *AgonResourceProvider) readReport(ctx context.Context, id string) (string, error) {
	rep, sessions, err := report.Get(ctx, p.db, id)
	if err != nil {
		return "", err
	}
	buf := strings.Builder{}
	_ = json.NewEncoder(&buf).Encode(map[string]any{
		"report":   rep,
		"sessions": sessions,
	})
	return buf.String(), nil
}

// --- AgonToolProvider ---

type AgonToolProvider struct {
	db    *sql.DB
	store storage.Storage
}

func NewAgonToolProvider(db *sql.DB, store storage.Storage) *AgonToolProvider {
	return &AgonToolProvider{db: db, store: store}
}

func (p *AgonToolProvider) List(ctx context.Context) []MCPTool {
	return []MCPTool{
		MCPTool{
			Name:        "create_report",
			Description: "File a report: your analysis of the athlete's progress and current state (training load, trends, fitness, risks, recommendations), written in Markdown. A report stands on its own; it does not need a race or a period. Read the training data resources first (agon://analytics/summary, agon://activities, agon://goals, agon://reports for earlier reports). Optionally, the report can rewrite the training schedule: pass schedule with a window starting today or later and the sessions for it. Every planned session in the window (added by hand or by an earlier report) is replaced; omit schedule.to to replace everything from schedule.from onwards, however far ahead. Read agon://schedule/planned first and include any sessions you want to keep. Returns the stored report and the sessions it scheduled.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"title":   map[string]any{"type": "string", "description": "Short title, e.g. 'Base block review, week 6'"},
					"summary": map[string]any{"type": "string", "description": "One or two sentences with the key takeaway"},
					"body":    map[string]any{"type": "string", "description": "The full analysis in Markdown"},
					"author":  map[string]any{"type": "string", "description": "Who wrote the report, e.g. your model name"},
					"schedule": map[string]any{
						"type":        "object",
						"description": "Optional change to the training schedule. Leave out to only file the analysis.",
						"properties": map[string]any{
							"from":     map[string]any{"type": "string", "description": "First day of the window to replace (YYYY-MM-DD); today or later"},
							"to":       map[string]any{"type": "string", "description": "Last day of the window (YYYY-MM-DD). Omit to replace the whole schedule from 'from' onwards."},
							"sessions": scheduleSessionsSchema(),
						},
						"required": []string{"from", "sessions"},
					},
				},
				"required": []string{"title", "body"},
			},
		},
		MCPTool{
			Name:        "create_goal",
			Description: "Create a new training goal (weekly or monthly distance target).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"type":         map[string]any{"type": "string", "description": "weekly_distance or monthly_distance", "enum": []string{"weekly_distance", "monthly_distance"}},
					"targetMeters": map[string]any{"type": "number", "description": "Target distance in meters"},
				},
				"required": []string{"type", "targetMeters"},
			},
		},
		MCPTool{
			Name:        "set_activity_workout",
			Description: "Mark a training's workout type and, for interval trainings, replace the full list of interval segments (read the current ones from agon://activities/{id}/workout first if you only want to change some). Each interval is given by a start and a length, either in time (seconds from the start of the training) or in distance (meters from the start). The server derives each interval's time range, distance, average pace and heart rate from the pace/heart-rate profile. Intervals must not overlap. Pass an empty workoutType to clear the workout.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"activityId":  map[string]any{"type": "string", "description": "Training ID (from agon://activities)"},
					"workoutType": map[string]any{"type": "string", "description": "Workout type", "enum": []string{"", "easy", "long", "tempo", "hills", "intervals", "race", "other"}},
					"intervals": map[string]any{
						"type":        "array",
						"description": "Interval segments (only when workoutType is intervals)",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"kind":   map[string]any{"type": "string", "enum": []string{"warmup", "work", "recovery", "cooldown"}},
								"basis":  map[string]any{"type": "string", "enum": []string{"time", "distance"}, "description": "Unit of start and length: time = seconds, distance = meters. Defaults to time."},
								"start":  map[string]any{"type": "number", "description": "Seconds (basis time) or meters (basis distance) from the start of the training"},
								"length": map[string]any{"type": "number", "description": "Duration in seconds (basis time) or length in meters (basis distance); must be > 0"},
								"label":  map[string]any{"type": "string", "description": "Optional label, e.g. 'Rep 1' or '400 m'"},
							},
							"required": []string{"kind", "start", "length"},
						},
					},
				},
				"required": []string{"activityId", "workoutType"},
			},
		},
	}
}

func (p *AgonToolProvider) Call(ctx context.Context, name string, argsJSON string) ([]MCPToolContentPart, error) {
	// Each tool decodes its arguments from the JSON string into a concrete struct.
	switch name {
	case "create_report":
		return p.callCreateReport(ctx, argsJSON)
	case "create_goal":
		return p.callCreateGoal(ctx, argsJSON)
	case "set_activity_workout":
		return p.callSetActivityWorkout(ctx, argsJSON)
	default:
		return nil, fmt.Errorf("tool not found: %s", name)
	}
}

func makeContent(text string) ([]MCPToolContentPart, error) {
	return []MCPToolContentPart{NewTextContent(text)}, nil
}

func (p *AgonToolProvider) callCreateReport(ctx context.Context, argsJSON string) ([]MCPToolContentPart, error) {
	if p.db == nil {
		return makeContent("Database not available")
	}

	var args report.Input
	if err := json.NewDecoder(strings.NewReader(argsJSON)).Decode(&args); err != nil {
		return makeContent(fmt.Sprintf("Invalid arguments: %v", err))
	}

	rep, sessions, err := report.Create(ctx, p.db, args, report.Today())
	if err != nil {
		return makeContent(fmt.Sprintf("Failed to create report: %v", err))
	}

	buf := strings.Builder{}
	_ = json.NewEncoder(&buf).Encode(map[string]any{
		"report":   rep,
		"sessions": sessions,
	})
	msg := "Report filed."
	if rep.ScheduleFrom != "" {
		window := rep.ScheduleFrom + " onwards"
		if rep.ScheduleTo != "" {
			window = rep.ScheduleFrom + " to " + rep.ScheduleTo
		}
		msg = fmt.Sprintf("Report filed. Schedule %s: %d sessions removed, %d added.", window, rep.SessionsRemoved, rep.SessionsAdded)
	}
	return makeContent(fmt.Sprintf("%s\n\n%s", msg, buf.String()))
}

func (p *AgonToolProvider) callCreateGoal(ctx context.Context, argsJSON string) ([]MCPToolContentPart, error) {
	if p.db == nil {
		return makeContent("Database not available")
	}

	var args CreateGoalArgs
	dec := json.NewDecoder(strings.NewReader(argsJSON))
	if err := dec.Decode(&args); err != nil {
		return makeContent(fmt.Sprintf("Invalid arguments: %v", err))
	}

	if args.Type == "" {
		return makeContent("type is required (weekly_distance or monthly_distance)")
	}
	if args.TargetMeters <= 0 {
		return makeContent("targetMeters must be > 0")
	}

	goal := planning.Goal{
		ID:           fmt.Sprintf("goal-%d", time.Now().UnixNano()),
		Type:         args.Type,
		TargetMeters: args.TargetMeters,
		Active:       true,
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	if err := planning.InsertGoal(ctx, p.db, goal); err != nil {
		return makeContent(fmt.Sprintf("Failed to create goal: %v", err))
	}

	buf := strings.Builder{}
	_ = json.NewEncoder(&buf).Encode(goal)
	return makeContent(fmt.Sprintf("Goal created successfully.\n\n%s", buf.String()))
}

func (p *AgonToolProvider) callSetActivityWorkout(ctx context.Context, argsJSON string) ([]MCPToolContentPart, error) {
	if p.db == nil {
		return makeContent("Database not available")
	}

	var args SetActivityWorkoutArgs
	if err := json.NewDecoder(strings.NewReader(argsJSON)).Decode(&args); err != nil {
		return makeContent(fmt.Sprintf("Invalid arguments: %v", err))
	}
	if args.ActivityID == "" {
		return makeContent("activityId is required")
	}

	rec, err := activities.SaveWorkout(ctx, p.db, p.store, args.ActivityID, args.WorkoutType, args.Intervals)
	if err != nil {
		return makeContent(fmt.Sprintf("Failed to update workout: %v", err))
	}

	buf := strings.Builder{}
	_ = json.NewEncoder(&buf).Encode(map[string]any{
		"id":          rec.ID,
		"workoutType": rec.WorkoutType,
		"intervals":   rec.Intervals,
	})
	return makeContent(fmt.Sprintf("Workout updated for %s.\n\n%s", rec.ID, buf.String()))
}

func countWork(intervals []activities.Interval) int {
	n := 0
	for _, iv := range intervals {
		if iv.Kind == activities.IntervalKindWork {
			n++
		}
	}
	return n
}

func scheduleSessionsSchema() map[string]any {
	return map[string]any{
		"type":        "array",
		"description": "Dated training sessions inside the window; several on one date are allowed. Days without a session are rest days. Pass an empty list to clear the window.",
		"items": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"date":                   map[string]any{"type": "string", "description": "Session date YYYY-MM-DD"},
				"trainingType":           map[string]any{"type": "string", "description": "e.g. run, bike, swim, rest, strength"},
				"title":                  map[string]any{"type": "string", "description": "Short session title"},
				"description":            map[string]any{"type": "string", "description": "Detailed session description (supports Markdown)"},
				"targetDistanceMeters":   map[string]any{"type": "number", "description": "Target distance in meters"},
				"targetDurationSeconds":  map[string]any{"type": "number", "description": "Target duration in seconds"},
				"targetPaceSecondsPerKm": map[string]any{"type": "number", "description": "Target pace in sec/km"},
				"targetHeartRateMin":     map[string]any{"type": "number", "description": "Minimum target heart rate"},
				"targetHeartRateMax":     map[string]any{"type": "number", "description": "Maximum target heart rate"},
				"intensity":              map[string]any{"type": "string", "enum": planning.Intensities},
				"notes":                  map[string]any{"type": "string", "description": "Coach notes or instructions"},
			},
			"required": []string{"date"},
		},
	}
}
