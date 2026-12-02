package robot

import "fmt"

// Robot is the terminal-command path: telemetry polling, room enumeration and
// the base-station actions with no funcRequest equivalent. Everything else goes
// through robotapi.
type Robot struct {
	c   *Client
	cmd Commands
}

func New(c *Client, cmd Commands) *Robot {
	return &Robot{c: c, cmd: cmd}
}

func (r *Robot) exec(cmd string) error {
	if cmd == "" {
		return fmt.Errorf("command not configured")
	}
	_, err := r.c.Exec(cmd)
	return err
}

func (r *Robot) Explore() error         { return r.exec(r.cmd.Explore) }
func (r *Robot) WaterBaseCharge() error { return r.exec(r.cmd.WaterBaseCharge) }
func (r *Robot) MarkWaterBase() error   { return r.exec(r.cmd.MarkWaterBase) }
func (r *Robot) FillHumidifier() error  { return r.exec(r.cmd.FillHumidifier) }

func (r *Robot) Raw(cmd string) (string, error) {
	return r.c.Exec(cmd)
}

// CleanMode reads the clean mode the robot has persisted. This is the only
// source of truth for it: the vendor app, funcID 1043 and mundus all write the
// same record, so anything held in memory goes stale the moment one of the
// others changes it.
func (r *Robot) CleanMode() (CleanMode, error) {
	var m CleanMode
	if r.cmd.ProbeCleanMode == "" {
		return m, fmt.Errorf("clean-mode probe not configured")
	}
	out, err := r.c.Exec(r.cmd.ProbeCleanMode)
	if err != nil {
		return m, err
	}
	if !decodeJSON(out, &m) || m.Type == "" {
		return m, fmt.Errorf("parse clean mode: %q", out)
	}
	return m, nil
}

// Poll reads current telemetry over the terminal. Every probe is best-effort;
// missing fields leave zero/unknown values rather than failing the whole poll.
// Battery, fan level and the human-readable run state come from the brain-status
// dump; the numeric WorkingStatus and cloud-connection flag come from the iot dump.
func (r *Robot) Poll() (State, error) {
	st := State{Battery: -1, HAState: "idle"}

	if out, err := r.c.Exec(r.cmd.ProbeBrain); err == nil {
		if dump, ok := parseBrain(out); ok {
			st.FaultsRead = true
			st.Faults = dump.faultNames()
			st.ErrorCodes = dump.errorCodes()
			b := dump.Status
			if b.BatteryPercent != nil {
				st.Battery = *b.BatteryPercent
			}
			if b.FanLevel != nil {
				st.FanSpeed = FanLevelToHA(*b.FanLevel)
			}
			st.RunState = b.CurrRunningState
			st.Charging = b.IsCharging
			st.Docked = b.IsCharging || b.IsOnChargeBase || b.IsOnBase
			if b.IsFanFault {
				st.ErrorCode = 1
			}
		}
	}

	if out, err := r.c.Exec(r.cmd.ProbeIot); err == nil {
		if s, ok := parseIotState(out); ok {
			st.WorkingStatus = s.Srv.State
			st.CloudConnected = s.CloudConn.IsConnected
		}
	}

	st.HAState = r.resolveHAState(st)
	return st, nil
}

func (r *Robot) resolveHAState(st State) string {
	ha := "idle"
	if st.WorkingStatus != 0 {
		ha = workingStatusToHA(st.WorkingStatus)
	} else if st.RunState != "" {
		ha = runStateToHA(st.RunState)
	}
	if (st.Charging || st.Docked) && ha == "idle" {
		ha = "docked"
	}
	return ha
}
