const GEOMETRY_NAMES = [
  '', 'POINT', 'LINESTRING', 'POLYGON', 'MULTIPOINT',
  'MULTILINESTRING', 'MULTIPOLYGON', 'GEOMETRYCOLLECTION',
]

// Query results transport WKB bytes as Base64 through JSON.
export function formatGeometry(value: string): string {
  try {
    const bytes = Uint8Array.from(atob(value), character => character.charCodeAt(0))
    const view = new DataView(bytes.buffer)
    let offset = 0

    function readGeometry(depth = 0): { type: number, dimensions: string, body: string, text: string } {
      if (depth > 64) throw new Error('Geometry nesting is too deep')
      const byteOrder = view.getUint8(offset++)
      if (byteOrder !== 0 && byteOrder !== 1) throw new Error('Invalid WKB byte order')
      const littleEndian = byteOrder === 1
      const readUint32 = () => {
        const result = view.getUint32(offset, littleEndian)
        offset += 4
        return result
      }
      const readDouble = () => {
        const result = view.getFloat64(offset, littleEndian)
        offset += 8
        return result
      }

      const encodedType = readUint32()
      const typeCode = encodedType & 0x1fffffff
      // Support ISO WKB dimension offsets and EWKB dimension/SRID flags.
      const dimensionCode = Math.floor(typeCode / 1000)
      if (dimensionCode > 3) throw new Error('Unsupported WKB geometry type')
      const type = typeCode % 1000
      const name = GEOMETRY_NAMES[type]
      if (!name) throw new Error('Unsupported WKB geometry type')
      const hasZ = Boolean(encodedType & 0x80000000) || dimensionCode === 1 || dimensionCode === 3
      const hasM = Boolean(encodedType & 0x40000000) || dimensionCode === 2 || dimensionCode === 3
      const dimensions = hasZ ? (hasM ? ' ZM' : ' Z') : (hasM ? ' M' : '')
      const coordinateSize = 2 + Number(hasZ) + Number(hasM)
      if (encodedType & 0x20000000) readUint32() // WKT omits the EWKB SRID.

      const readCoordinate = (allowEmpty = false) => {
        const coordinates = Array.from({ length: coordinateSize }, readDouble)
        if (allowEmpty && coordinates.every(Number.isNaN)) return 'EMPTY'
        if (!coordinates.every(Number.isFinite)) throw new Error('Invalid WKB coordinate')
        return coordinates.join(' ')
      }
      const readList = (minimumBytes: number, readItem: () => string): string[] => {
        const count = readUint32()
        if (count > Math.floor((view.byteLength - offset) / minimumBytes)) {
          throw new Error('Invalid WKB item count')
        }
        return Array.from({ length: count }, readItem)
      }
      const wrap = (items: string[]) => items.length ? `(${items.join(', ')})` : 'EMPTY'
      const readLine = () => wrap(readList(coordinateSize * 8, () => readCoordinate()))

      let body: string
      if (type === 1) {
        const coordinate = readCoordinate(true)
        body = coordinate === 'EMPTY' ? coordinate : `(${coordinate})`
      } else if (type === 2) {
        body = readLine()
      } else if (type === 3) {
        body = wrap(readList(4, readLine))
      } else {
        body = wrap(readList(5, () => {
          const child = readGeometry(depth + 1)
          if (type === 7) return child.text
          if (child.type !== type - 3 || child.dimensions !== dimensions) {
            throw new Error('Invalid WKB multi-geometry member')
          }
          return child.body
        }))
      }
      return { type, dimensions, body, text: `${name}${dimensions}${body === 'EMPTY' ? ' ' : ''}${body}` }
    }

    const geometry = readGeometry()
    if (offset !== view.byteLength) return value
    return geometry.text
  } catch {
    return value
  }
}
