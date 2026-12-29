package lq

import _ "embed"

// 编译时与 Go 绑定一起打包，独立运行助手时无需额外的协议文件。
//go:embed liqi.json
var LiqiJSON string
