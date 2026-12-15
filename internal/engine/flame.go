package engine

import (
	"encoding/json"
	"regexp"
	"time"
)

// Only return the current interval, never the original conversation extensions.
type FlameInfo struct {
	Days     int    `json:"days"`
	State    int    `json:"state"`
	Until    int64  `json:"until"`
	Progress string `json:"progress,omitempty"`
}

var recoveryProgress = regexp.MustCompile(`重燃中?\s*([0-9]{1,2}/[0-9]{1,2})`)

func readFlame(core []ProtoField) *FlameInfo {
	for _, entry := range childMsgs(core, 11) {
		if firstStr(entry, 1) == "a:consecutive_chat_data" {
			return flameAt(firstStr(entry, 2), time.Now().Unix())
		}
	}
	return nil
}

func flameAt(raw string, now int64) *FlameInfo {
	var data struct {
		Intervals []struct {
			Start, End  int64
			Days, State int
			Text        string
			Short       string `json:"simplify_text"`
		} `json:"flame_infos"`
		Count struct {
			Days   int   `json:"consecutive_count"`
			Expiry int64 `json:"expire_time"`
		} `json:"consecutive_count_info"`
	}
	if json.Unmarshal([]byte(raw), &data) != nil {
		return nil
	}
	for _, f := range data.Intervals {
		if f.Start <= 0 || f.Start > now || f.End <= now || f.Days < 0 {
			continue
		}
		out := &FlameInfo{Days: f.Days, State: f.State, Until: f.End}
		if m := recoveryProgress.FindStringSubmatch(f.Text + " " + f.Short); len(m) > 1 {
			out.Progress = m[1]
		}
		return out
	}
	if data.Count.Expiry > now && data.Count.Days > 0 {
		return &FlameInfo{Days: data.Count.Days, Until: data.Count.Expiry}
	}
	return nil
}
