export interface TicketImageQuality {
  width: number
  height: number
  brightness: number
  contrast: number
  edgeScore: number
  warnings: string[]
  blocked: boolean
}

export interface PreparedTicketImage {
  base64: string
  mime: string
  dataUrl: string
  width: number
  height: number
  quality: TicketImageQuality
  trimmed: boolean
}

const loadImage = (file: File): Promise<HTMLImageElement> =>
  new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onerror = () => reject(new Error('图片读取失败，请重试'))
    reader.onload = () => {
      const img = new window.Image()
      img.onerror = () => reject(new Error('图片解析失败，请更换 JPG/PNG 图片'))
      img.onload = () => resolve(img)
      img.src = reader.result as string
    }
    reader.readAsDataURL(file)
  })

const makeCanvas = (width: number, height: number) => {
  const canvas = document.createElement('canvas')
  canvas.width = Math.max(1, Math.round(width))
  canvas.height = Math.max(1, Math.round(height))
  return canvas
}

const getContext = (canvas: HTMLCanvasElement) => {
  const ctx = canvas.getContext('2d', { willReadFrequently: true })
  if (!ctx) throw new Error('当前浏览器不支持图片处理')
  return ctx
}

const analyzeImage = (img: HTMLImageElement) => {
  const scale = Math.min(1, 320 / Math.max(img.naturalWidth, img.naturalHeight))
  const canvas = makeCanvas(img.naturalWidth * scale, img.naturalHeight * scale)
  const ctx = getContext(canvas)
  ctx.drawImage(img, 0, 0, canvas.width, canvas.height)
  const { data } = ctx.getImageData(0, 0, canvas.width, canvas.height)
  const lum = new Float32Array(canvas.width * canvas.height)
  let sum = 0
  let sumSq = 0
  let count = 0
  for (let i = 0; i < lum.length; i++) {
    const p = i * 4
    const value = data[p] * 0.299 + data[p + 1] * 0.587 + data[p + 2] * 0.114
    lum[i] = value
    sum += value
    sumSq += value * value
    count++
  }
  const brightness = sum / Math.max(1, count)
  const contrast = Math.sqrt(Math.max(0, sumSq / Math.max(1, count) - brightness * brightness))

  let edgeSum = 0
  let edgeCount = 0
  for (let y = 1; y < canvas.height - 1; y++) {
    for (let x = 1; x < canvas.width - 1; x++) {
      const i = y * canvas.width + x
      const gx = Math.abs(lum[i + 1] - lum[i - 1])
      const gy = Math.abs(lum[i + canvas.width] - lum[i - canvas.width])
      edgeSum += Math.min(255, gx + gy)
      edgeCount++
    }
  }
  const edgeScore = edgeSum / Math.max(1, edgeCount)

  const rowEnergy = new Float32Array(canvas.height)
  const colEnergy = new Float32Array(canvas.width)
  let totalEnergy = 0
  for (let y = 1; y < canvas.height - 1; y++) {
    for (let x = 1; x < canvas.width - 1; x++) {
      const i = y * canvas.width + x
      const energy = Math.min(255, Math.abs(lum[i + 1] - lum[i - 1]) + Math.abs(lum[i + canvas.width] - lum[i - canvas.width]))
      if (energy > 24) {
        rowEnergy[y] += energy
        colEnergy[x] += energy
        totalEnergy += energy
      }
    }
  }

  let full = { x: 0, y: 0, width: canvas.width, height: canvas.height }
  if (totalEnergy > 0) {
    const threshold = totalEnergy * 0.015
    let left = 0
    let right = canvas.width - 1
    let top = 0
    let bottom = canvas.height - 1
    let acc = 0
    for (let x = 0; x < canvas.width; x++) {
      acc += colEnergy[x]
      if (acc >= threshold) { left = x; break }
    }
    acc = 0
    for (let x = canvas.width - 1; x >= 0; x--) {
      acc += colEnergy[x]
      if (acc >= threshold) { right = x; break }
    }
    acc = 0
    for (let y = 0; y < canvas.height; y++) {
      acc += rowEnergy[y]
      if (acc >= threshold) { top = y; break }
    }
    acc = 0
    for (let y = canvas.height - 1; y >= 0; y--) {
      acc += rowEnergy[y]
      if (acc >= threshold) { bottom = y; break }
    }
    const padX = Math.round(canvas.width * 0.025)
    const padY = Math.round(canvas.height * 0.025)
    left = Math.max(0, left - padX)
    right = Math.min(canvas.width - 1, right + padX)
    top = Math.max(0, top - padY)
    bottom = Math.min(canvas.height - 1, bottom + padY)
    const width = right - left + 1
    const height = bottom - top + 1
    if (width >= canvas.width * 0.35 && height >= canvas.height * 0.35 && width <= canvas.width * 0.98 && height <= canvas.height * 0.98) {
      full = { x: left, y: top, width, height }
    }
  }

  return { canvas, brightness, contrast, edgeScore, trim: full }
}

export const prepareTicketImage = async (file: File): Promise<PreparedTicketImage> => {
  const img = await loadImage(file)
  const analysis = analyzeImage(img)
  const warnings: string[] = []
  if (img.naturalWidth < 600 || img.naturalHeight < 600) {
    warnings.push('图片分辨率偏低，请用原相机重新拍摄，不要使用截图或压缩图')
  }
  if (analysis.brightness < 35) warnings.push('画面偏暗，请补光后重拍')
  if (analysis.brightness > 240) warnings.push('画面过亮或反光，请避开灯光直射')
  if (analysis.contrast < 15) warnings.push('对比度偏低，请把票面拍清楚')
  if (analysis.edgeScore < 4) warnings.push('画面可能模糊或票面占比太小，请靠近并保持稳定')
  const blocked = img.naturalWidth < 480 || img.naturalHeight < 480 || analysis.brightness < 18 || analysis.brightness > 252

  const sx = analysis.trim.x / analysis.canvas.width
  const sy = analysis.trim.y / analysis.canvas.height
  const sw = analysis.trim.width / analysis.canvas.width
  const sh = analysis.trim.height / analysis.canvas.height
  const trimmed = sx > 0.005 || sy > 0.005 || sw < 0.995 || sh < 0.995
  const cropWidth = img.naturalWidth * sw
  const cropHeight = img.naturalHeight * sh

  let maxSide = 4096
  let quality = 0.92
  let dataUrl = ''
  let outputWidth = 0
  let outputHeight = 0
  for (let attempt = 0; attempt < 4; attempt++) {
    const scale = Math.min(1, maxSide / Math.max(cropWidth, cropHeight))
    outputWidth = Math.round(cropWidth * scale)
    outputHeight = Math.round(cropHeight * scale)
    const canvas = makeCanvas(outputWidth, outputHeight)
    const ctx = getContext(canvas)
    ctx.fillStyle = '#ffffff'
    ctx.fillRect(0, 0, canvas.width, canvas.height)
    ctx.drawImage(img, sx * img.naturalWidth, sy * img.naturalHeight, cropWidth, cropHeight, 0, 0, outputWidth, outputHeight)
    dataUrl = canvas.toDataURL('image/jpeg', quality)
    if ((dataUrl.split(',')[1] || '').length <= 10.5 * 1024 * 1024) break
    quality = Math.max(0.72, quality - 0.07)
    if (quality <= 0.72 && maxSide > 3072) maxSide = 3072
  }

  const base64 = dataUrl.split(',')[1] || ''
  if (!base64 || base64.length > 10.5 * 1024 * 1024) {
    throw new Error('图片处理后仍然过大，请重新拍摄或选择更小的图片')
  }

  return {
    base64,
    mime: 'image/jpeg',
    dataUrl,
    width: outputWidth,
    height: outputHeight,
    quality: {
      width: img.naturalWidth,
      height: img.naturalHeight,
      brightness: Math.round(analysis.brightness),
      contrast: Math.round(analysis.contrast),
      edgeScore: Number(analysis.edgeScore.toFixed(1)),
      warnings,
      blocked
    },
    trimmed
  }
}
