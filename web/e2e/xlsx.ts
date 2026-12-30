// Playwright takes a Buffer; the web tsconfig has no Node types.
declare const Buffer: { from(bytes: Uint8Array): never }

const crcTable = Array.from({ length: 256 }, (_, n) => {
  for (let k = 0; k < 8; k++) n = n & 1 ? (n >>> 1) ^ 0xedb88320 : n >>> 1
  return n >>> 0
})
const crc32 = (bytes: Uint8Array) => (bytes.reduce((c, b) => crcTable[(c ^ b) & 0xff]! ^ (c >>> 8), 0xffffffff) ^ 0xffffffff) >>> 0

// zip packs files without compressing them.
function zip(files: Record<string, string>): Uint8Array {
  const text = new TextEncoder()
  const out: number[] = []
  const directory: number[] = []
  const le = (n: number, bytes: number) => Array.from({ length: bytes }, (_, i) => (n >>> (8 * i)) & 0xff)
  for (const [path, body] of Object.entries(files)) {
    const [name, data] = [text.encode(path), text.encode(body)]
    const sizes = [...le(20, 2), ...le(0, 2), ...le(0, 2), ...le(0, 2), ...le(0x21, 2), ...le(crc32(data), 4), ...le(data.length, 4), ...le(data.length, 4), ...le(name.length, 2), ...le(0, 2)]
    directory.push(...le(0x02014b50, 4), ...le(20, 2), ...sizes, ...le(0, 2), ...le(0, 2), ...le(0, 2), ...le(0, 4), ...le(out.length, 4), ...name)
    out.push(...le(0x04034b50, 4), ...sizes, ...name, ...data)
  }
  const n = Object.keys(files).length
  return Uint8Array.from([...out, ...directory, ...le(0x06054b50, 4), ...le(0, 4), ...le(n, 2), ...le(n, 2), ...le(directory.length, 4), ...le(out.length, 4), ...le(0, 2)])
}

// xlsx is an Excel file of one sheet, up to 26 columns, for an upload whose rows name what the run itself created.
export function xlsx(name: string, rows: (string | number)[][]) {
  const cell = (v: string | number, at: string) => (typeof v === 'number' ? `<c r="${at}"><v>${v}</v></c>` : `<c r="${at}" t="inlineStr"><is><t>${v}</t></is></c>`)
  const head = '<?xml version="1.0" encoding="UTF-8" standalone="yes"?>'
  const main = 'http://schemas.openxmlformats.org/spreadsheetml/2006/main'
  const office = 'http://schemas.openxmlformats.org/officeDocument/2006/relationships'
  const rels = 'http://schemas.openxmlformats.org/package/2006/relationships'
  const type = 'application/vnd.openxmlformats-officedocument.spreadsheetml'
  const bytes = zip({
    '[Content_Types].xml': `${head}<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="${type}.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="${type}.worksheet+xml"/></Types>`,
    '_rels/.rels': `${head}<Relationships xmlns="${rels}"><Relationship Id="rId1" Type="${office}/officeDocument" Target="xl/workbook.xml"/></Relationships>`,
    'xl/workbook.xml': `${head}<workbook xmlns="${main}" xmlns:r="${office}"><sheets><sheet name="Sheet1" sheetId="1" r:id="rId1"/></sheets></workbook>`,
    'xl/_rels/workbook.xml.rels': `${head}<Relationships xmlns="${rels}"><Relationship Id="rId1" Type="${office}/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`,
    'xl/worksheets/sheet1.xml': `${head}<worksheet xmlns="${main}"><sheetData>${rows.map((r, y) => `<row r="${y + 1}">${r.map((v, x) => cell(v, `${String.fromCharCode(65 + x)}${y + 1}`)).join('')}</row>`).join('')}</sheetData></worksheet>`,
  })
  return { name, mimeType: `${type}.sheet`, buffer: Buffer.from(bytes) }
}
