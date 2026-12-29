package main

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/EndlessCheng/mahjong-helper/util"
	"github.com/EndlessCheng/mahjong-helper/util/model"
)

const testHand = `["1p","2p","3p","4p","0p","6p","7p","8p","9p","1s","2s","3s","4z"]`

func testRound(t *testing.T) *majsoulRoundData {
	oldConf, oldDebug := gameConf, debugMode
	gameConf = &gameConfig{currentActiveMajsoulAccountID: 42, MajsoulAccountIDs: []int{42}}
	debugMode = true // 测试时不吞掉 panic
	t.Cleanup(func() { gameConf, debugMode = oldConf, oldDebug })
	d := &majsoulRoundData{}
	d.roundData = newGame(d)
	d.skipOutput = true
	return d
}

func feedRound(t *testing.T, d *majsoulRoundData, raw string) error {
	t.Helper()
	d.msg = new(majsoulMessage)
	if err := json.Unmarshal([]byte(raw), d.msg); err != nil {
		t.Fatal(err)
	}
	return d.analysis()
}

func playRound(t *testing.T, d *majsoulRoundData, messages ...string) {
	t.Helper()
	for _, raw := range messages {
		if err := feedRound(t, d, raw); err != nil {
			t.Fatalf("%s: %v", raw, err)
		}
	}
}

func TestMajsoulInit(t *testing.T) {
	for name, raw := range map[string]string{
		"sha256":  `{"sha256":"x","tiles":` + testHand + `}`,
		"md5":     `{"md5":"x","tiles":` + testHand + `}`,
		"zero":    `{"chang":0,"ju":0,"tiles":` + testHand + `}`,
		"record":  `{"tiles":[],"tiles1":` + testHand + `}`,
		"opens":   `{"tiles":[],"opens":[{"seat":0,"tiles":["1z"]},{"seat":1,"tiles":` + testHand + `,"count":[4]}]}`,
		"partial": `{"opens":[{"seat":1,"tiles":["2z"]}],"tiles":` + testHand + `}`,
	} {
		t.Run(name, func(t *testing.T) {
			d := testRound(t)
			playRound(t, d, `{"seat_list":[1,42,3,4],"is_game_start":false}`, raw)
			if d.selfSeat != 1 || d.dealer != 3 || util.CountOfTiles34(d.counts) != 13 || d.numRedFives[1] != 1 {
				t.Fatalf("seat %d dealer %d hand %v red %v", d.selfSeat, d.dealer, d.counts, d.numRedFives)
			}
		})
	}
}

func TestMajsoulCombinedInit(t *testing.T) {
	d := testRound(t)
	counts := make([]int, 34)
	counts[9], counts[10], counts[11], counts[12] = 4, 4, 4, 1
	raw, _ := json.Marshal(counts)
	playRound(t, d, `{"seat_list":[1,42,3],"chang":1,"ju":2,"ben":3,"doras":["6z"],"opens":[{"seat":1,"count":`+string(raw)+`}]}`)
	if d.playerNumber != 3 || d.selfSeat != 1 || d.roundNumber != 6 || d.benNumber != 3 || d.dealer != 1 || d.counts[9] != 4 || d.leftCounts[32] != 3 {
		t.Fatal("combined init failed")
	}
	playRound(t, d, `{"opens":[{"seat":1,"count":`+string(raw)+`,"tiles":`+testHand+`}]}`)
	if d.numRedFives[1] != 1 || d.counts[9] != 1 {
		t.Fatal("count obscured explicit tiles")
	}
	before := append([]int(nil), d.counts...)
	for _, bad := range []string{`{"sha256":"x"}`, `{"chang":0,"ju":3,"tiles":` + testHand + `}`, `{"seat_list":[42,1,2,3],"opens":[{"seat":0,"count":[1000000000]}]}`, `{"tiles0":["1z"]}`} {
		if err := feedRound(t, d, bad); err == nil || !reflect.DeepEqual(before, d.counts) || d.selfSeat != 1 || d.playerNumber != 3 {
			t.Fatalf("invalid init changed state: %s", bad)
		}
	}
}

func TestMajsoulTsumogiri(t *testing.T) {
	for _, tc := range []struct {
		name, draw, discard string
		tile                int
	}{
		{"duplicate", `{"seat":0,"tile":"","left_tile_count":50}`, `{"seat":0,"tile":"5p","moqie":true,"is_liqi":false}`, 13},
		{"known", `{"seat":0,"tile":"5p"}`, `{"seat":0,"tile":"5p","moqie":true}`, 13},
		{"red", `{"seat":0,"left_tile_count":50}`, `{"seat":0,"tile":"0s","moqie":true}`, 22},
		{"knownRed", `{"seat":0,"tile":"0s"}`, `{"seat":0,"tile":"0s","moqie":true}`, 22},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := testRound(t)
			playRound(t, d, `{"seat_list":[42,1,2,3],"chang":0,"ju":0,"tiles":`+testHand+`}`)
			before := append([]int(nil), d.counts...)
			left := d.leftCounts[tc.tile]
			playRound(t, d, tc.draw, tc.discard)
			if !reflect.DeepEqual(before, d.counts) || d.leftCounts[tc.tile] != left-1 || !reflect.DeepEqual(d.numRedFives, []int{0, 1, 0}) || len(d.globalDiscardTiles) != 1 {
				t.Fatalf("hand %v red %v left %v", d.counts, d.numRedFives, d.leftCounts)
			}
		})
	}
}

func TestMajsoulMeldTsumogiri(t *testing.T) {
	d := testRound(t)
	playRound(t, d, `{"md5":"x","tiles":`+testHand+`}`)
	d.players[0].melds = []*model.Meld{{MeldType: model.MeldTypeChi, Tiles: []int{9, 10, 11}}}
	d.counts[9], d.counts[10], d.counts[11] = 0, 0, 0
	playRound(t, d, `{"seat":0,"tile":"5p","moqie":true}`)
	if d.counts[13] != 1 || d.leftCounts[13] != 2 {
		t.Fatal("meld draw counted incorrectly")
	}
	if err := feedRound(t, d, `{"seat":0,"tile":"5p","moqie":false,"is_liqi":true}`); err == nil || d.players[0].isReached || d.counts[13] != 1 {
		t.Fatal("missing draw corrupted hand")
	}
}

func TestMajsoulNuki(t *testing.T) {
	d := testRound(t)
	playRound(t, d, `{"seat_list":[1,42,3],"chang":0,"ju":1,"tiles":`+testHand+`}`)
	d.players[1].canIppatsu = true
	playRound(t, d, `{"seat":2,"moqie":false,"left_tile_count":52}`, `{"seat":2,"moqie":false,"is_liqi":false}`)
	if !d.players[1].canIppatsu || d.leftCounts[30] != 3 {
		t.Fatal("false positive nuki")
	}
	playRound(t, d, `{"seat":2,"moqie":false,"tile_state":0}`)
	if d.players[1].nukiDoraNum != 1 || d.players[1].canIppatsu || d.leftCounts[30] != 2 || d.counts[30] != 1 {
		t.Fatal("opponent nuki")
	}
	playRound(t, d, `{"seat":1,"tile":"9s"}`, `{"seat":1,"moqie":false,"tile_state":0}`)
	if d.players[0].nukiDoraNum != 1 || d.counts[30] != 0 || d.leftCounts[30] != 2 {
		t.Fatal("self nuki")
	}
	playRound(t, d, `{"seat":1,"moqie":true}`)
	if d.players[0].nukiDoraNum != 2 || d.counts[30] != 0 || d.leftCounts[30] != 1 {
		t.Fatal("drawn north")
	}
	playRound(t, d, `{"seat_list":[42,1,2,3],"tiles":`+testHand+`,"sha256":"x"}`, `{"seat":1,"moqie":true}`)
	if d.players[1].nukiDoraNum != 0 || d.leftCounts[30] != 3 {
		t.Fatal("four player nuki")
	}
}

func TestMajsoulRecordCache(t *testing.T) {
	msg := &majsoulMessage{SHA256: "test"}
	if round, ben, err := msg.roundNumbers(); err != nil || round != 0 || ben != 0 {
		t.Fatal("missing default round fields")
	}
	cache := newGameAnalysisCache("record", 0)
	outOfRange := maxBenCount
	msg.Ben = &outOfRange
	if err := cache.runMajsoulRecordAnalysisTask(majsoulRoundActions{{Name: "RecordNewRound", Action: msg}}); err == nil {
		t.Fatal("bad cache index accepted")
	}
	rc := &roundAnalysisCache{}
	rc.addSelfDiscardTile(13, 0, false)
	rc.addSelfDiscardTile(14, 0, true)
	if len(rc.cache) != 2 || rc.cache[0].selfDiscardTile != 13 || rc.cache[1].selfDiscardTile != 14 || rc.cache[1].aiAttackDiscardTile != -1 {
		t.Fatal("missing draw overwrote previous discard")
	}
}

func TestMajsoulRecordDefaults(t *testing.T) {
	d := testRound(t)
	playRound(t, d, `{"seat_list":[42,1,2],"sha256":"x","tiles":`+testHand+`}`)
	var actions majsoulRoundActions
	if err := json.Unmarshal([]byte(`[
        {"name":"RecordDealTile","data":{"tile":"9s"}},
        {"name":"RecordBaBei","data":{"tile_state":0}},
        {"name":"RecordDealTile","data":{"tile":"8s"}},
        {"name":"RecordDiscardTile","data":{"tile":"0p"}}
    ]`), &actions); err != nil {
		t.Fatal(err)
	}
	for _, action := range actions {
		d.msg = action.Action
		if err := d.analysis(); err != nil {
			t.Fatal(err)
		}
	}
	if d.players[0].nukiDoraNum != 1 || d.counts[30] != 0 || d.numRedFives[1] != 0 || d.counts[13] != 0 || util.CountOfTiles34(d.counts) != 13 {
		t.Fatal("missing zero values misclassified record messages")
	}
}
