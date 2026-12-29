package api

import (
	"encoding/json"
	"io/ioutil"
	"reflect"
	"strings"
	"testing"

	"github.com/EndlessCheng/mahjong-helper/platform/majsoul/proto/lq"
	"github.com/golang/protobuf/proto"
)

func TestLiqiMethods(t *testing.T) {
	raw, err := ioutil.ReadFile("../proto/lq/liqi.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Nested struct {
			LQ struct {
				Nested map[string]struct {
					Methods map[string]struct{ RequestType, ResponseType string }
				}
			}
		}
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	client := reflect.TypeOf((*WebSocketClient)(nil))
	for _, service := range []string{"Lobby", "FastTest", "Route"} {
		methods := schema.Nested.LQ.Nested[service].Methods
		if len(methods) == 0 {
			t.Fatalf("empty service %s", service)
		}
		for name, rpc := range methods {
			method := lq.FindMethod(service, name)
			wrapper, ok := client.MethodByName(strings.Title(name))
			if method == nil || !ok || method.In(1).Elem().Name() != rpc.RequestType || method.Out(0).Elem().Name() != rpc.ResponseType || wrapper.Type.In(1) != method.In(1) || wrapper.Type.Out(0) != method.Out(0) {
				t.Errorf("inconsistent method %s.%s", service, name)
			}
		}
	}
	if lq.FindMethod("Unknown", "authGame") != nil {
		t.Fatal("unexpected service fallback")
	}
}

func TestLiqiNewRound(t *testing.T) {
	round := &lq.ActionNewRound{Sha256: "test", Opens: []*lq.NewRoundOpenedTiles{{Seat: 1, Tiles: []string{"0p"}}}}
	data, err := proto.Marshal(round)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := (&lq.ActionPrototype{Name: "ActionNewRound", Data: data}).ParseData()
	if err != nil || !proto.Equal(round, decoded) {
		t.Fatalf("decode: %v, %v", decoded, err)
	}
}
