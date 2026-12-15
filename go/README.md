# contractG Go 桌面版

本地生成可编辑的 Word 购销合同（.docx）和 Excel 产品报价单（.xlsx）。Go 负责资料存储、文档计算、模板填充、文件生成和 PDF 处理。HTML、CSS、JavaScript 随可执行文件一起打包，macOS 使用独立 WebKit 窗口。无需启动 Python、Node 或外部 Web 服务。

![单据编辑界面](preview.png)

## 开始使用

在本机双击 [contractG.app](dist/contractG.app) 或 [run.command](run.command)。Apple Silicon 的 [DMG 安装包](dist/contractG.dmg) 使用本机临时签名，未做开发者公证。Windows 和 Linux 的 amd64 构建使用默认浏览器显示相同界面，使用左下角的退出按钮结束进程。

1. 空资料库可点右上角 **导入旧版资料**。程序尝试定位上级 Python 项目，并复制客户、商品、公司、关联印章、可用模板和历史价格。已有数据时可单独导入 Excel。原件不变，后续两版的数据互相独立。
2. 在 **公司管理** 添加供方，在 **客户管理** 添加需方。可粘贴开票信息进行识别，另可为签约公司配置 PNG、JPEG 印章。请将 Excel 中的长账号、电话和税号存为文本，以保留前导零。
3. 在 **商品管理** 维护品名、规格、材质、备注、数量、单价和金额。数量支持最多 8 位小数，单价支持 2 位小数。每行金额按数量乘单价四舍五入到分，再汇总。导入 Excel 时会重新计算金额。旧商品未填写数量时默认取 1，原有单位不会变成材质。
4. 在 **单据生成** 选择合同或报价单。添加商品可按汉字、拼音或首字母搜索。选择客户后按品名、规格和材质匹配该客户的历史单价，找不到时使用商品库单价。双击明细可调整本次单据中的商品资料。
5. 点击生成，文件保存在本地输出文件夹。点击结果可打开文件，重名文件自动增加序号。

## 生成合同

- 甲方为供方，使用公司资料。乙方为需方，使用客户资料。签约资料中的代理人默认取联系人，另有开户银行、账号、税号和电话。单据内的修改只作用于当前合同。
- 合同编号原样写入 Word。归档日期用于文件名。交货地点、收货人姓名和联系方式可从乙方资料带入，按实际收货信息修改。填写交货时间、运输方式并选择运费承担方。
- 在 **金额汇总** 选择预付款方式。**总金额百分比** 默认为 10%，可填 0 到 100，预付款随合同总额变化并四舍五入到分。**固定金额** 以元为单位直接填写，商品变化时金额保持不变，不得超过合同总额。两种模式均支持两位小数，切换时分别保留输入，新建单据时重置。
- 发货时间默认收到预付款后 3 日内，也可填写具体日期或期限。内置模板沿用钢材购销、含 13% 增值税等条款。签署前请核对全部条款。
- 合同只合计商品金额，自动生成数量合计、金额合计和人民币大写。技术服务费仅适用于报价单。报价有效期为 1 到 90 天，报价单编号仍附加三位随机数。

[Word 合同示例](dist/examples/合同.docx) · [报价单示例](dist/examples/报价单.pdf) 使用虚构资料。

## 模板与 PDF

- 在 **模板管理** 导出参考模板，修改后重新导入并设为默认。合同使用 .docx，报价单使用 .xlsx。原资料库中的旧 Excel 合同模板文件会保留，生成新合同时请使用 Word 模板。删除模板只移除应用管理的副本。
- Word 模板在正文表格中用一行放入 `{{序号}}`、`{{品名}}`、`{{规格}}`、`{{材质}}`、`{{备注}}`、`{{数量}}`、`{{单价}}`、`{{金额}}`。含 `{{品名}}` 的行按商品数重复。合计行使用 `{{数量合计}}`、`{{合计金额}}`、`{{金额大写}}`。请使用普通段落或非嵌套表格，页眉和页脚中的文字保持不变。
- 其他字段可参照 [Word 模板](forms/合同模板参考.docx)。`{{预付款说明}}` 自动填入含单位的完整表述，如“合同总金额的10%”或“人民币 1000.00 元”。`{{预付款金额}}` 只填入以元为单位的数值。旧模板的“合同总金额的 {{预付款}} %”会自动适配两种模式。自定义比例表述可将含百分号的整段替换为 `{{预付款说明}}`。`{{发货时间}}` 填入完整时间短语。报价单仍支持 Excel 表头识别与旧版占位符。
- 可勾选同时生成 PDF、图片式 PDF 和盖章。Word 文件本身无需安装 Office 即可生成。转换为 PDF 需要 LibreOffice，Excel 另支持 Windows 版 Microsoft Excel。可通过环境变量 `CONTRACTG_SOFFICE` 指定 soffice 可执行文件。PDF 转换失败时已生成的 Word 或 Excel 文件仍可打开。
- 图片式 PDF 在 macOS 使用 CoreGraphics，其他平台需将 Poppler 的 pdftoppm 加入 PATH。请安装中文字体。印章图片仅叠加在 PDF 中，合同放在末页左下方，报价单放在每页右下方。请核对分页和印章位置。
- 在 **Excel 转 PDF** 页选好图片式 PDF 和印章选项，再拖入或选择 XLSX。上传文件上限为 45 MB。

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
