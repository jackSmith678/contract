# contractG Go 桌面版

本地生成购销合同和产品报价单。Go 负责资料存储、文档计算、模板填充、文件生成和 PDF 处理。HTML、CSS、JavaScript 随可执行文件一起打包，macOS 使用独立 WebKit 窗口。无需启动 Python、Node 或外部 Web 服务。

![单据编辑界面](preview.png)

## 开始使用

在本机双击 [contractG.app](dist/contractG.app) 或 [run.command](run.command)。Apple Silicon 的 [DMG 安装包](dist/contractG.dmg) 使用本机临时签名，未做开发者公证。Windows 和 Linux 的 amd64 构建使用默认浏览器显示相同界面，使用左下角的退出按钮结束进程。

1. 空资料库可点右上角 **导入旧版资料**。程序尝试定位上级 Python 项目，并复制客户、商品、公司、关联印章、可用模板和历史价格。已有数据时可单独导入 Excel。原件不变，后续两版的数据互相独立。
2. 也可以直接在 **公司管理** 添加乙方，粘贴开票信息并解析，选择或上传 PNG、JPEG 印章，确认预览后保存。多家公司可以设置默认主体。
3. 在客户、商品管理中新增、编辑、筛选、排序或批量删除。导出的 Excel 可作为导入格式参考。导入时跳过重复或无效记录并报告行号。客户按名称、商品按名称和型号区分。长账号、电话和税号在 Excel 中应存为文本。
4. 在 **单据生成** 中选客户和公司、填写编号、日期、交货时间、付款方式。报价有效期支持 1 到 90 天。选择商品时可用汉字、拼音或首字母检索。切换客户会重新匹配历史单价，找不到时用商品库单价。双击明细可调整数量、单价和备注。
5. 技术服务费可关闭，默认取商品小计的 10% 和 1,500 元中的较高值。服务费按分四舍五入。生成时附加三位随机数，重名文件自动增加序号。可直接点结果打开文件，或通过侧栏打开输出目录。
6. 在 **Excel 转 PDF** 页先选择图片式 PDF 和印章选项，再拖入或选择一个 XLSX。转换失败会显示原因。单据生成过程中如果 PDF 转换失败，已保存的 Excel 仍可打开。

[示例合同](dist/examples/合同.pdf) · [示例报价单](dist/examples/报价单.pdf) 使用虚构测试资料。

## 模板与 PDF

- 在模板管理中分别设置合同和报价单的默认模板。导出参考模板后可直接编辑并重新导入。导入不会替换原文件。删除模板只移除应用管理的副本。
- 双花括号字段支持甲乙方资料、合同编号、合同编号完整、报价单编号、签订日期、交货时间、交货条款、付款方式、报价有效期、合同总金额（商品小计）、技术服务费、合计金额和文档类型。完整定义见 [document.go](document.go)。
- 每张表使用一行商品占位符，例如 `{{序号}}`、`{{商品名称}}`、`{{规格型号}}`、`{{单位}}`、`{{数量}}`、`{{单价}}`、`{{金额}}`、`{{备注}}`。支持英文别名和 `{{ITEMS_START}}`、`{{ITEMS}}` 行标记。也可按表头识别紧接着的明细行。普通固定文字不会自动替换。复杂公式、跨行合并和自定义分页需要用实际样本验证。
- PDF 转换依赖 LibreOffice，也可在 Windows 使用本机 Excel。可以通过环境变量 `CONTRACTG_SOFFICE` 指定 soffice 可执行文件。macOS 的图片式 PDF 使用 CoreGraphics，其他平台需把 Poppler 的 pdftoppm 加入 PATH。请安装中文字体。盖章是每页右下角叠加印章图片，不提供证书数字签名。
- 默认仅输出 Excel。按需启用 PDF、图片式 PDF 和盖章，生成后记忆选择。上传文件上限 45 MB。请在发送前核对主体、金额、固定条款、分页和印章位置。

## 数据和启动参数

macOS 默认资料目录为 `~/Library/Application Support/contractG-Go`。窗口上方的 **数据目录** 按钮可直接打开。备份时请复制整个目录，其中包含 store.json、templates、seals 和 output。客户、价格、印章均以本地文件保存，未加密。请避免多个进程同时编辑同一资料库。

- `-home /path/to/data` 或环境变量 `CONTRACTG_GO_HOME` 指定独立资料目录。
- `-legacy /path/to/Release-contractG-main` 指向原项目根目录，移走 app 后可用。迁移需在界面确认。
- `-server` 在终端打印临时本地 URL，供浏览器测试。程序仅监听 127.0.0.1 的随机端口，不需要联网加载前端资源。

## 构建和验证

使用 Go 1.27.5，macOS 需要 Xcode 命令行工具。本机已把 Go 工具链放入用户缓存。下面的命令从 go 目录执行。

```sh
export PATH="$HOME/Library/Caches/contractG-Go/go1.27.5/bin:$PATH"
go run .
./build-macos.sh --dmg
go vet ./...
go test ./...
LEGACY_TEST=1 PDF_TEST=1 go test -count=1 -v ./...
```

迁移集成测试需要相邻的原项目，PDF 集成测试需要转换程序。测试资料写入临时目录。界面测试使用 Node、Playwright 和 Chrome，运行方式为 `node tests/ui.cjs ./dist/contractG.app/Contents/MacOS/contractG`。

```sh
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o dist/contractG-windows-amd64.exe .
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o dist/contractG-linux-amd64 .
```

Windows 和 Linux 也可在准备好对应 WebView 依赖与 C++ 编译工具后使用 `go build -tags webview .` 构建独立窗口版本。
