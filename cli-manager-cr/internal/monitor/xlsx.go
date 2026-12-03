package monitor

import (
	"archive/zip"
	"fmt"
	"io"
	"strings"
	"time"
)

// WriteXlsx 는 표본을 Excel 통합 문서(.xlsx, 시트 하나)로 쓴다 (D183 "export to excel").
// 열: 시각(날짜·시각 서식, 이 PC 의 시간대) · CPU (%) · 메모리 (%). 값이 없는 칸은 비운다.
// 표 오른쪽에 **꺾은선 차트**(CPU 파랑·메모리 초록, 세로 0~100% 25% 간격, 가로 hh:mm:ss)를 넣는다 — 차트는 시트의 데이터 범위를
// 가리키므로 Excel 에서 값을 고치면 차트도 바뀐다(2026-12-03 사용자 "excel 의 데이터를 이용해서 꺾은선 그래프를", D185).
// 외부 라이브러리 없이 최소 OOXML(SpreadsheetML + DrawingML 차트)만 쓴다.
func WriteXlsx(w io.Writer, szSheet string, slHeader [3]string, slSamples []Sample, loc *time.Location) error {
	if loc == nil {
		loc = time.Local
	}
	pZip := zip.NewWriter(w)
	files := []xlsxPart{
		{"[Content_Types].xml", g_cszContentTypes},
		{"_rels/.rels", g_cszRootRels},
		{"xl/workbook.xml", fmt.Sprintf(g_cszWorkbook, xmlEscape(sheetName(szSheet)))},
		{"xl/_rels/workbook.xml.rels", g_cszWorkbookRels},
		{"xl/styles.xml", g_cszStyles},
		{"xl/worksheets/sheet1.xml", sheetXml(slHeader, slSamples, loc)},
	}
	if len(slSamples) > 0 {
		files[0].szBody = g_cszContentTypesChart
		files = append(files,
			xlsxPart{"xl/worksheets/_rels/sheet1.xml.rels", g_cszSheetRels},
			xlsxPart{"xl/drawings/drawing1.xml", g_cszDrawing},
			xlsxPart{"xl/drawings/_rels/drawing1.xml.rels", g_cszDrawingRels},
			xlsxPart{"xl/charts/chart1.xml", chartXml(sheetName(szSheet), slHeader, slSamples, loc)},
		)
	}
	for _, file := range files {
		pFile, errCreate := pZip.Create(file.szName)
		if errCreate != nil {
			return errCreate
		}
		if _, errWrite := io.WriteString(pFile, file.szBody); errWrite != nil {
			return errWrite
		}
	}
	return pZip.Close()
}

// xlsxPart 는 통합 문서 안의 파일 하나다.
type xlsxPart struct {
	szName string
	szBody string
}

// sheetName 은 시트 이름 규칙(31자, []:*?/\ 금지)에 맞춘다.
func sheetName(sz string) string {
	sz = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`[]:*?/\`, r) {
			return '_'
		}
		return r
	}, strings.TrimSpace(sz))
	if sz == "" {
		sz = "monitor"
	}
	if r := []rune(sz); len(r) > 31 {
		sz = string(r[:31])
	}
	return sz
}

// excelSerial 은 시각을 Excel 날짜 일련번호(1900 체계, 1899-12-30 기준 일수)로 바꾼다.
func excelSerial(t time.Time, loc *time.Location) float64 {
	tLocal := t.In(loc)
	tWall := time.Date(tLocal.Year(), tLocal.Month(), tLocal.Day(), tLocal.Hour(), tLocal.Minute(), tLocal.Second(), 0, time.UTC)
	tBase := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
	return tWall.Sub(tBase).Hours() / 24
}

func sheetXml(slHeader [3]string, slSamples []Sample, loc *time.Location) string {
	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
		`<cols><col min="1" max="1" width="21" customWidth="1"/><col min="2" max="3" width="13" customWidth="1"/></cols><sheetData>`)
	sb.WriteString(`<row r="1">`)
	for iCol, szHead := range slHeader {
		fmt.Fprintf(&sb, `<c r="%c1" t="inlineStr" s="2"><is><t>%s</t></is></c>`, 'A'+iCol, xmlEscape(szHead))
	}
	sb.WriteString(`</row>`)
	for iIdx, sample := range slSamples {
		iRow := iIdx + 2
		fmt.Fprintf(&sb, `<row r="%d"><c r="A%d" s="1"><v>%.8f</v></c>`, iRow, iRow, excelSerial(time.UnixMilli(sample.M_i64At), loc))
		if sample.M_f64Cpu >= 0 {
			fmt.Fprintf(&sb, `<c r="B%d"><v>%.1f</v></c>`, iRow, sample.M_f64Cpu)
		}
		if sample.M_f64Mem >= 0 {
			fmt.Fprintf(&sb, `<c r="C%d"><v>%.1f</v></c>`, iRow, sample.M_f64Mem)
		}
		sb.WriteString(`</row>`)
	}
	sb.WriteString(`</sheetData>`)
	if len(slSamples) > 0 {
		sb.WriteString(`<drawing r:id="rId1"/>`) // 꺾은선 차트(xl/drawings/drawing1.xml)
	}
	sb.WriteString(`</worksheet>`)
	return sb.String()
}

func xmlEscape(sz string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(sz)
}

const g_cszContentTypes = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
	`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
	`<Default Extension="xml" ContentType="application/xml"/>` +
	`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` +
	`<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>` +
	`<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>` +
	`</Types>`

const g_cszRootRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
	`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>` +
	`</Relationships>`

const g_cszWorkbook = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
	`<sheets><sheet name="%s" sheetId="1" r:id="rId1"/></sheets></workbook>`

const g_cszWorkbookRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
	`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>` +
	`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>` +
	`</Relationships>`

// 서식 0: 기본, 1: 날짜·시각(yyyy-mm-dd hh:mm:ss), 2: 굵게(머리글).
const g_cszStyles = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` +
	`<numFmts count="1"><numFmt numFmtId="164" formatCode="yyyy\-mm\-dd\ hh:mm:ss"/></numFmts>` +
	`<fonts count="2"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="11"/><name val="Calibri"/></font></fonts>` +
	`<fills count="2"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill></fills>` +
	`<borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders>` +
	`<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>` +
	`<cellXfs count="3"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>` +
	`<xf numFmtId="164" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/>` +
	`<xf numFmtId="0" fontId="1" fillId="0" borderId="0" xfId="0" applyFont="1"/></cellXfs>` +
	`<cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles>` +
	`</styleSheet>`

// ── 꺾은선 차트 (D185) ──────────────────────────────────────────────

// sheetRef 는 수식에 쓰는 시트 이름이다('이름', 작은따옴표는 두 번).
func sheetRef(szSheet string) string {
	return "'" + strings.ReplaceAll(szSheet, "'", "''") + "'"
}

// chartXml 은 시트의 A(시각)·B(CPU)·C(메모리) 열을 가리키는 꺾은선 차트다.
// 가로축은 글자 축(시각 hh:mm:ss — 초 단위 표본이라, 점이 많으면 건너뛰어 표시). auto=0 으로 Excel 이 날짜 축으로 바꾸지 않게 한다
// (날짜 축이면 하루 단위로 묶여 모든 점이 한 자리에 몰린다 — Excel 16 으로 확인), 세로축은 0~100% 25% 간격, 빈 칸은 선을 끊는다.
// 캐시 값(numCache)도 함께 넣어 차트를 다시 계산하지 않는 프로그램에서도 그려지게 한다.
func chartXml(szSheet string, slHeader [3]string, slSamples []Sample, loc *time.Location) string {
	iLast := len(slSamples) + 1
	szRef := xmlEscape(sheetRef(szSheet))
	iSkip := len(slSamples) / 10
	if iSkip < 1 {
		iSkip = 1
	}
	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<c:chartSpace xmlns:c="http://schemas.openxmlformats.org/drawingml/2006/chart" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
		`<c:roundedCorners val="0"/><c:chart>`)
	fmt.Fprintf(&sb, `<c:title><c:tx><c:rich><a:bodyPr/><a:p><a:pPr><a:defRPr sz="1200" b="1"/></a:pPr><a:r><a:rPr lang="ko-KR" sz="1200" b="1"/><a:t>%s</a:t></a:r></a:p></c:rich></c:tx><c:overlay val="0"/></c:title>`, xmlEscape(szSheet))
	sb.WriteString(`<c:autoTitleDeleted val="0"/><c:plotArea><c:layout/><c:lineChart><c:grouping val="standard"/><c:varyColors val="0"/>`)
	type series struct {
		iIdx    int
		szCol   string
		szName  string
		szColor string
		fnValue func(Sample) float64
	}
	for _, ser := range []series{
		{0, "B", slHeader[1], "4F8CFF", func(s Sample) float64 { return s.M_f64Cpu }},
		{1, "C", slHeader[2], "22C55E", func(s Sample) float64 { return s.M_f64Mem }},
	} {
		fmt.Fprintf(&sb, `<c:ser><c:idx val="%d"/><c:order val="%d"/>`, ser.iIdx, ser.iIdx)
		fmt.Fprintf(&sb, `<c:tx><c:strRef><c:f>%s!$%s$1</c:f><c:strCache><c:ptCount val="1"/><c:pt idx="0"><c:v>%s</c:v></c:pt></c:strCache></c:strRef></c:tx>`,
			szRef, ser.szCol, xmlEscape(ser.szName))
		fmt.Fprintf(&sb, `<c:spPr><a:ln w="19050" cap="rnd"><a:solidFill><a:srgbClr val="%s"/></a:solidFill><a:round/></a:ln></c:spPr><c:marker><c:symbol val="none"/></c:marker>`, ser.szColor)
		fmt.Fprintf(&sb, `<c:cat><c:numRef><c:f>%s!$A$2:$A$%d</c:f><c:numCache><c:formatCode>hh:mm:ss</c:formatCode><c:ptCount val="%d"/>`, szRef, iLast, len(slSamples))
		for iIdx, sample := range slSamples {
			fmt.Fprintf(&sb, `<c:pt idx="%d"><c:v>%.8f</c:v></c:pt>`, iIdx, excelSerial(time.UnixMilli(sample.M_i64At), loc))
		}
		sb.WriteString(`</c:numCache></c:numRef></c:cat>`)
		fmt.Fprintf(&sb, `<c:val><c:numRef><c:f>%s!$%s$2:$%s$%d</c:f><c:numCache><c:formatCode>0.0</c:formatCode><c:ptCount val="%d"/>`, szRef, ser.szCol, ser.szCol, iLast, len(slSamples))
		for iIdx, sample := range slSamples {
			if f64 := ser.fnValue(sample); f64 >= 0 {
				fmt.Fprintf(&sb, `<c:pt idx="%d"><c:v>%.1f</c:v></c:pt>`, iIdx, f64)
			}
		}
		sb.WriteString(`</c:numCache></c:numRef></c:val><c:smooth val="0"/></c:ser>`)
	}
	sb.WriteString(`<c:marker val="1"/><c:axId val="500000001"/><c:axId val="500000002"/></c:lineChart>`)
	fmt.Fprintf(&sb, `<c:catAx><c:axId val="500000001"/><c:scaling><c:orientation val="minMax"/></c:scaling><c:delete val="0"/><c:axPos val="b"/>`+
		`<c:numFmt formatCode="hh:mm:ss" sourceLinked="0"/><c:majorTickMark val="out"/><c:minorTickMark val="none"/><c:tickLblPos val="nextTo"/>`+
		`<c:crossAx val="500000002"/><c:crosses val="autoZero"/><c:auto val="0"/><c:lblAlgn val="ctr"/><c:lblOffset val="100"/>`+
		`<c:tickLblSkip val="%d"/><c:tickMarkSkip val="%d"/><c:noMultiLvlLbl val="0"/></c:catAx>`, iSkip, iSkip)
	sb.WriteString(`<c:valAx><c:axId val="500000002"/><c:scaling><c:orientation val="minMax"/><c:max val="100"/><c:min val="0"/></c:scaling><c:delete val="0"/><c:axPos val="l"/>` +
		`<c:majorGridlines><c:spPr><a:ln w="6350"><a:solidFill><a:srgbClr val="BFBFBF"/></a:solidFill><a:prstDash val="dash"/></a:ln></c:spPr></c:majorGridlines>` +
		`<c:numFmt formatCode="0&quot;%&quot;" sourceLinked="0"/><c:majorTickMark val="out"/><c:minorTickMark val="none"/><c:tickLblPos val="nextTo"/>` +
		`<c:crossAx val="500000001"/><c:crosses val="autoZero"/><c:crossBetween val="between"/><c:majorUnit val="25"/></c:valAx>`)
	sb.WriteString(`<c:spPr><a:noFill/><a:ln w="9525"><a:solidFill><a:srgbClr val="7F7F7F"/></a:solidFill></a:ln></c:spPr>`) // 그림 영역 외곽선
	sb.WriteString(`</c:plotArea><c:legend><c:legendPos val="b"/><c:overlay val="0"/></c:legend><c:plotVisOnly val="1"/><c:dispBlanksAs val="gap"/></c:chart></c:chartSpace>`)
	return sb.String()
}

const g_cszContentTypesChart = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
	`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
	`<Default Extension="xml" ContentType="application/xml"/>` +
	`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` +
	`<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>` +
	`<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>` +
	`<Override PartName="/xl/drawings/drawing1.xml" ContentType="application/vnd.openxmlformats-officedocument.drawing+xml"/>` +
	`<Override PartName="/xl/charts/chart1.xml" ContentType="application/vnd.openxmlformats-officedocument.drawingml.chart+xml"/>` +
	`</Types>`

const g_cszSheetRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
	`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/drawing" Target="../drawings/drawing1.xml"/>` +
	`</Relationships>`

const g_cszDrawingRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
	`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/chart" Target="../charts/chart1.xml"/>` +
	`</Relationships>`

// g_cszDrawing 은 차트를 표 오른쪽(E2 ~ S24)에 둔다.
const g_cszDrawing = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
	`<xdr:wsDr xmlns:xdr="http://schemas.openxmlformats.org/drawingml/2006/spreadsheetDrawing" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main">` +
	`<xdr:twoCellAnchor editAs="oneCell">` +
	`<xdr:from><xdr:col>4</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>1</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:from>` +
	`<xdr:to><xdr:col>19</xdr:col><xdr:colOff>0</xdr:colOff><xdr:row>24</xdr:row><xdr:rowOff>0</xdr:rowOff></xdr:to>` +
	`<xdr:graphicFrame macro=""><xdr:nvGraphicFramePr><xdr:cNvPr id="2" name="Chart 1"/><xdr:cNvGraphicFramePr/></xdr:nvGraphicFramePr>` +
	`<xdr:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/></xdr:xfrm>` +
	`<a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/chart">` +
	`<c:chart xmlns:c="http://schemas.openxmlformats.org/drawingml/2006/chart" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" r:id="rId1"/>` +
	`</a:graphicData></a:graphic></xdr:graphicFrame><xdr:clientData/></xdr:twoCellAnchor></xdr:wsDr>`
