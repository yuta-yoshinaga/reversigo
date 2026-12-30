package domain

import (
	"fmt"
	"strings"
	"testing"
)

func TestReversiSettingValidateMasuCnt(t *testing.T) {
	for _, tc := range []struct {
		count int
		valid bool
	}{{5, false}, {6, true}, {20, true}, {21, false}, {-1, false}, {0, false}, {1, false}, {7, true}} {
		t.Run(fmt.Sprint(tc.count), func(t *testing.T) {
			s := NewReversiSetting()
			s.MasuCnt = tc.count
			err := s.Validate()
			if (err == nil) != tc.valid {
				t.Fatalf("Validate() error=%v, valid=%v", err, tc.valid)
			}
			if !tc.valid && (!strings.Contains(err.Error(), "MasuCnt") || !strings.Contains(err.Error(), "6") || !strings.Contains(err.Error(), "20") || !strings.Contains(err.Error(), fmt.Sprint(tc.count))) {
				t.Fatalf("error %q must include value and bounds", err)
			}
		})
	}
}

func TestReversiSettingValidateMode(t *testing.T) {
	for _, tc := range []struct {
		mode  int
		valid bool
	}{{-1, false}, {0, true}, {1, true}, {2, false}} {
		t.Run(fmt.Sprint(tc.mode), func(t *testing.T) {
			s := NewReversiSetting()
			s.Mode = tc.mode
			err := s.Validate()
			if (err == nil) != tc.valid {
				t.Fatalf("Validate() error=%v, valid=%v", err, tc.valid)
			}
			if !tc.valid && (!strings.Contains(err.Error(), "Mode") || !strings.Contains(err.Error(), fmt.Sprint(tc.mode))) {
				t.Fatalf("error %q must include field and value", err)
			}
		})
	}
}

func TestReversiSettingValidatePlayer(t *testing.T) {
	for _, tc := range []struct {
		player int
		valid  bool
	}{{0, false}, {1, true}, {2, true}, {3, false}} {
		t.Run(fmt.Sprint(tc.player), func(t *testing.T) {
			s := NewReversiSetting()
			s.Player = tc.player
			err := s.Validate()
			if (err == nil) != tc.valid {
				t.Fatalf("Validate() error=%v, valid=%v", err, tc.valid)
			}
			if !tc.valid && (!strings.Contains(err.Error(), "Player") || !strings.Contains(err.Error(), fmt.Sprint(tc.player))) {
				t.Fatalf("error %q must include field and value", err)
			}
		})
	}
}

func TestReversiSettingValidateChoices(t *testing.T) {
	for _, field := range []struct {
		name string
		max  int
		set  func(*ReversiSetting, int)
	}{
		{"Type", 3, func(s *ReversiSetting, v int) { s.Type = v }},
		{"Assist", 1, func(s *ReversiSetting, v int) { s.Assist = v }},
		{"GameSpd", 2, func(s *ReversiSetting, v int) { s.GameSpd = v }},
		{"EndAnim", 1, func(s *ReversiSetting, v int) { s.EndAnim = v }},
	} {
		for value := -1; value <= field.max+1; value++ {
			t.Run(fmt.Sprintf("%s=%d", field.name, value), func(t *testing.T) {
				s := NewReversiSetting()
				field.set(s, value)
				err := s.Validate()
				if valid := value >= 0 && value <= field.max; (err == nil) != valid {
					t.Fatalf("Validate() error=%v, valid=%v", err, valid)
				}
				if err != nil && (!strings.Contains(err.Error(), field.name) || !strings.Contains(err.Error(), fmt.Sprint(value))) {
					t.Fatalf("error %q must include field and value", err)
				}
			})
		}
	}
}

func TestReversiSettingValidateColorLength(t *testing.T) {
	fields := []struct {
		name string
		set  func(*ReversiSetting, string)
	}{{"PlayerColor1", func(s *ReversiSetting, v string) { s.PlayerColor1 = v }}, {"PlayerColor2", func(s *ReversiSetting, v string) { s.PlayerColor2 = v }}, {"BackGroundColor", func(s *ReversiSetting, v string) { s.BackGroundColor = v }}, {"BorderColor", func(s *ReversiSetting, v string) { s.BorderColor = v }}}
	for _, field := range fields {
		t.Run(field.name, func(t *testing.T) {
			for _, length := range []int{0, 64} {
				s := NewReversiSetting()
				field.set(s, strings.Repeat("x", length))
				if err := s.Validate(); err != nil {
					t.Fatalf("length %d: Validate() error=%v", length, err)
				}
			}
			secret := strings.Repeat("s", 65)
			s := NewReversiSetting()
			field.set(s, secret)
			err := s.Validate()
			if err == nil || !strings.Contains(err.Error(), field.name) || !strings.Contains(err.Error(), "65") || !strings.Contains(err.Error(), "64") || strings.Contains(err.Error(), secret) {
				t.Fatalf("Validate() error=%v, want field and lengths without value", err)
			}
		})
	}
}

// TestReversiSettingReset checks the defaults, also after every setting changed.
func TestReversiSettingReset(t *testing.T) {
	want := ReversiSetting{
		Mode: DEF_MODE_ONE, Type: DEF_TYPE_NOR, Player: REVERSI_STS_BLACK, Assist: DEF_ASSIST_ON,
		GameSpd: DEF_GAME_SPD_MID, PlayCpuInterVal: DEF_GAME_SPD_MID_VAL2, PlayDrawInterVal: DEF_GAME_SPD_MID_VAL,
		EndAnim: DEF_END_ANIM_ON, EndDrawInterVal: 46, EndInterVal: 500,
		MasuCntMenu: DEF_MASU_CNT_8, MasuCnt: DEF_MASU_CNT_8_VAL,
		PlayerColor1: "#000000", PlayerColor2: "#FFFFFF", BackGroundColor: "#00FF00", BorderColor: "#000000",
	}
	setting := NewReversiSetting()
	if *setting != want {
		t.Errorf("new setting %+v, want %+v", *setting, want)
	}
	*setting = ReversiSetting{}
	setting.Reset()
	if *setting != want {
		t.Errorf("reset setting %+v, want %+v", *setting, want)
	}
}
