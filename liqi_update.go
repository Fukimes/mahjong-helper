package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/EndlessCheng/mahjong-helper/platform/majsoul/proto/lq"
	"github.com/EndlessCheng/mahjong-helper/platform/majsoul/tool"
)

var (
	checkLiqiOnly = flag.Bool("check-liqi", false, "检查雀魂协议更新并退出")
	autoCheckLiqi = flag.Bool("auto-check-liqi", true, "启动雀魂助手时在后台检查一次协议更新")
	liqiSource    = flag.String("liqi-source", tool.DefaultLiqiSource, "雀魂协议检测来源（en、zh、jp、legacy）")
)

func startLiqiCheck() {
	if *autoCheckLiqi {
		go reportLiqi()
	}
}

func reportLiqi() int {
	diff, err := tool.CheckLiqi(context.Background(), *liqiSource, lq.LiqiJSON)
	if err != nil {
		fmt.Fprintln(os.Stderr, "[雀魂协议] 检查失败，保留内置协议。", err)
		return 1
	}
	code, message := liqiStatus(diff)
	fmt.Printf("[雀魂协议 %s %s] %s\n", *liqiSource, diff.Prefix, message)
	return code
}

func liqiStatus(diff tool.LiqiDiff) (int, string) {
	if !diff.Changed() {
		return 0, fmt.Sprintf("与内置协议一致（%d 个 RPC）。", diff.LocalRPC)
	}
	code, status := 2, "检测到协议变化"
	if diff.NeedsReview() {
		code, status = 3, "远端缺少已有定义或成员，可能是旧版或不兼容版本"
	}
	return code, fmt.Sprintf("%s。RPC 数量 %d → %d，定义新增 %d、修改 %d、移除 %d。未修改任何文件。",
		status, diff.LocalRPC, diff.RemoteRPC, diff.Added, diff.Modified, diff.Removed)
}
