package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"reflect"
	"regexp"
	"time"
)

const DefaultLiqiSource = "en"

var liqiSources = map[string]string{
	"en":     majsoulJSURLPrefixEN,
	"jp":     majsoulJSURLPrefixJP,
	"zh":     "https://game.maj-soul.com/1/",
	"legacy": majsoulJSURLPrefixZH,
}

// 版本字段只能是单个路径段，避免拼接任意资源地址。
var resourceVersion = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$`)

func readAsset(ctx context.Context, url string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cache-Control", "no-cache")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s 返回 %s", url, resp.Status)
	}
	data, err := ioutil.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s 超过大小限制", url)
	}
	return data, nil
}

func fetchLiqi(ctx context.Context, base string) ([]byte, string, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	data, err := readAsset(ctx, base+"version.json", 64<<10)
	if err != nil {
		return nil, "", err
	}
	var version majsoulVersion
	if json.Unmarshal(data, &version) != nil || !resourceVersion.MatchString(version.ResVersion) {
		return nil, "", fmt.Errorf("version.json 中的资源版本无效")
	}
	data, err = readAsset(ctx, base+"resversion"+version.ResVersion+".json", 16<<20)
	if err != nil {
		return nil, "", err
	}
	var res majsoulResource
	if json.Unmarshal(data, &res) != nil || !resourceVersion.MatchString(res.Res.LiqiJson.Prefix) {
		return nil, "", fmt.Errorf("资源清单中缺少有效的 liqi.json 路径")
	}
	prefix := res.Res.LiqiJson.Prefix
	data, err = readAsset(ctx, base+prefix+"/res/proto/liqi.json", 8<<20)
	return data, prefix, err
}

type LiqiDiff struct {
	Prefix                   string
	LocalRPC, RemoteRPC      int
	Added, Modified, Removed int
	MissingMembers           bool
}

func (d LiqiDiff) Changed() bool     { return d.Added+d.Modified+d.Removed != 0 }
func (d LiqiDiff) NeedsReview() bool { return d.Removed > 0 || d.MissingMembers }

func parseSchema(raw []byte) (map[string]protoItem, int, error) {
	var schema liqi
	if err := json.Unmarshal(raw, &schema); err != nil {
		return nil, 0, err
	}
	entries := schema.Nested.LQ.Nested
	if len(entries["Lobby"]["methods"]) == 0 || len(entries["FastTest"]["methods"]) == 0 || len(entries["ActionNewRound"]["fields"]) == 0 {
		return nil, 0, fmt.Errorf("liqi.json 缺少 Lobby、FastTest 或 ActionNewRound 定义")
	}
	count := 0
	for _, item := range entries {
		count += len(item["methods"])
	}
	return entries, count, nil
}

// 按定义和成员名比较，忽略 JSON 排版和键顺序。不同服的版本号没有统一的先后关系。
func compareLiqi(local, remote []byte) (LiqiDiff, error) {
	old, n, err := parseSchema(local)
	if err != nil {
		return LiqiDiff{}, fmt.Errorf("本地协议无效：%w", err)
	}
	next, m, err := parseSchema(remote)
	if err != nil {
		return LiqiDiff{}, fmt.Errorf("远端协议无效：%w", err)
	}
	diff := LiqiDiff{LocalRPC: n, RemoteRPC: m}
	for name, item := range old {
		candidate, ok := next[name]
		if !ok {
			diff.Removed++
			continue
		}
		if reflect.DeepEqual(item, candidate) {
			continue
		}
		diff.Modified++
		for group, members := range item {
			for key := range members {
				if _, exists := candidate[group][key]; !exists {
					diff.MissingMembers = true
				}
			}
		}
	}
	diff.Added = len(next) - len(old) + diff.Removed
	return diff, nil
}

func CheckLiqi(ctx context.Context, source, local string) (LiqiDiff, error) {
	base, ok := liqiSources[source]
	if !ok {
		return LiqiDiff{}, fmt.Errorf("未知来源 %q，可选 en、zh、jp、legacy", source)
	}
	data, prefix, err := fetchLiqi(ctx, base)
	if err != nil {
		return LiqiDiff{}, err
	}
	diff, err := compareLiqi([]byte(local), data)
	diff.Prefix = prefix
	return diff, err
}

// 仅供显式运行的协议生成工具使用，检查更新不会进入写入流程。
func FetchLatestLiqiJson(filePath string) error {
	data, _, err := fetchLiqi(context.Background(), liqiSources[DefaultLiqiSource])
	if err != nil {
		return err
	}
	if _, _, err := parseSchema(data); err != nil {
		return err
	}
	return ioutil.WriteFile(filePath, data, 0644)
}
