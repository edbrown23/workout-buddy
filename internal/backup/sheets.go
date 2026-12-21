package backup

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/edbrown23/workout-buddy/internal/db"
	"github.com/edbrown23/workout-buddy/internal/routine"
)

const endpoint = "https://sheets.googleapis.com/v4/spreadsheets"

type object = map[string]any
type client struct {
	http *http.Client
	url  string
}
type tab struct {
	ID    int
	Title string
	Rows  [][]any
}

func tables(rows []db.BackupRowsRow) ([]tab, error) {
	log := tab{101, "Training Log", [][]any{{"Date", "Routine", "Exercise", "Status", "Working sets (lb × count)", "Top sets (lb × count)", "Unit", "RIR", "Next lb", "Notes", "Workout ID", "Exercise ID", "Key"}}}
	sets := tab{102, "Sets", [][]any{{"Date", "Routine", "Exercise", "Position", "Type", "Weight (lb)", "Count", "Unit", "Workout ID", "Exercise ID", "Set ID", "Key"}}}
	var current int64
	var plan routine.Exercise
	var summary []any
	for _, r := range rows {
		date := r.WorkoutDate.Time.Format("2006-01-02")
		workout, lift := strconv.FormatInt(r.WorkoutID, 10), strconv.FormatInt(r.ExerciseID, 10)
		if current != r.ExerciseID {
			current = r.ExerciseID
			plan = routine.Exercise{}
			if err := json.Unmarshal(r.Prescription, &plan); err != nil {
				return nil, err
			}
			summary = []any{date, r.RoutineDay, plan.Name, r.State, "", "", plan.Unit, nil, nil, r.Notes, workout, lift, r.ExerciseKey}
			if r.Rir != nil {
				summary[7] = *r.Rir
			}
			if r.NextLb != nil {
				summary[8] = *r.NextLb
			}
			log.Rows = append(log.Rows, summary)
		}
		if r.SetID == nil {
			continue
		}
		kind, index := "Working", 4
		if *r.IsTop {
			kind, index = "Top", 5
		}
		var weight any
		label := "?"
		if r.WeightLb != nil {
			weight = *r.WeightLb
			label = strconv.FormatFloat(*r.WeightLb, 'f', -1, 64)
		}
		value := summary[index].(string)
		if value != "" {
			value += ", "
		}
		summary[index] = value + fmt.Sprintf("%s × %d", label, *r.Amount)
		sets.Rows = append(sets.Rows, []any{date, r.RoutineDay, plan.Name, *r.PositionNo, kind, weight, *r.Amount, plan.Unit, workout, lift, strconv.FormatInt(*r.SetID, 10), r.ExerciseKey})
	}
	return []tab{log, sets}, nil
}

func (c client) call(ctx context.Context, path string, body, result any) error {
	method := "GET"
	var buf bytes.Buffer
	if body != nil {
		method = "POST"
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, c.url+path, &buf)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return errors.New("Sheets connection or OAuth failure")
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("Sheets HTTP %d", resp.StatusCode)
	}
	if result != nil {
		return json.NewDecoder(resp.Body).Decode(result)
	}
	return nil
}

func (c client) create(ctx context.Context) (string, error) {
	tabs, _ := tables(nil)
	var sheets []object
	for _, t := range tabs {
		sheets = append(sheets, object{"properties": object{"sheetId": t.ID, "title": t.Title, "gridProperties": object{"frozenRowCount": 1}}})
	}
	var result struct{ SpreadsheetID string }
	err := c.call(ctx, "", object{"properties": object{"title": "Workout Buddy Backup"}, "sheets": sheets}, &result)
	if err != nil {
		return "", err
	}
	if result.SpreadsheetID == "" {
		return "", errors.New("missing spreadsheet ID")
	}
	return result.SpreadsheetID, nil
}

// Use typed cells so notes beginning with '=' stay literal. An unbounded row
// range clears stale values below the new snapshot in the same batch.
func update(t tab) object {
	rows := make([]object, 0, len(t.Rows))
	for _, row := range t.Rows {
		cells := make([]object, 0, len(row))
		for _, v := range row {
			cell := object{}
			switch x := v.(type) {
			case string:
				cell["userEnteredValue"] = object{"stringValue": x}
			case nil:
			default:
				cell["userEnteredValue"] = object{"numberValue": x}
			}
			cells = append(cells, cell)
		}
		rows = append(rows, object{"values": cells})
	}
	return object{"updateCells": object{"range": object{"sheetId": t.ID, "endColumnIndex": len(t.Rows[0])}, "rows": rows, "fields": "userEnteredValue"}}
}

func (c client) write(ctx context.Context, id string, tabs []tab) error {
	var meta struct {
		Sheets []struct {
			Properties struct {
				SheetID        int
				Title          string
				GridProperties struct{ RowCount int }
			}
		}
	}
	path := "/" + id
	if err := c.call(ctx, path+"?fields=sheets.properties", nil, &meta); err != nil {
		return err
	}
	var requests []object
	for _, t := range tabs {
		count := 0
		for _, sheet := range meta.Sheets {
			p := sheet.Properties
			if p.SheetID == t.ID && p.Title == t.Title {
				count = p.GridProperties.RowCount
			}
		}
		if count == 0 {
			return errors.New("backup tab missing or renamed")
		}
		if n := len(t.Rows) - count; n > 0 {
			requests = append(requests, object{"appendDimension": object{"sheetId": t.ID, "dimension": "ROWS", "length": n}})
		}
		requests = append(requests, update(t))
		requests = append(requests, object{"repeatCell": object{
			"range":  object{"sheetId": t.ID, "endRowIndex": 1, "endColumnIndex": len(t.Rows[0])},
			"cell":   object{"userEnteredFormat": object{"backgroundColor": object{"red": 0.74, "green": 0.96, "blue": 0.4}, "textFormat": object{"bold": true}}},
			"fields": "userEnteredFormat(backgroundColor,textFormat.bold)"}})
	}
	return c.call(ctx, path+":batchUpdate", object{"requests": requests}, nil)
}
