import jsQR from './jsQR.js'

export async function decodeQrFromImage(file: File | Blob): Promise<string> {
  // Method 1: Native BarcodeDetector (Chrome, Edge, etc.)
  if (typeof window !== 'undefined' && 'BarcodeDetector' in window) {
    try {
      const detector = new (window as any).BarcodeDetector({ formats: ['qr_code'] })
      const imageBitmap = await createImageBitmap(file)
      const barcodes = await detector.detect(imageBitmap)
      if (barcodes && barcodes.length > 0 && barcodes[0].rawValue) {
        return barcodes[0].rawValue
      }
    } catch (e) {
      console.warn('BarcodeDetector fallback to jsQR:', e)
    }
  }

  // Method 2: jsQR with Canvas
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = (e) => {
      const img = new Image()
      img.onload = () => {
        const canvas = document.createElement('canvas')
        const ctx = canvas.getContext('2d')
        if (!ctx) {
          reject(new Error('无法创建 Canvas 绘图上下文'))
          return
        }

        let width = img.naturalWidth || img.width
        let height = img.naturalHeight || img.height

        const maxDim = 1600
        if (width > maxDim || height > maxDim) {
          const ratio = Math.min(maxDim / width, maxDim / height)
          width = Math.round(width * ratio)
          height = Math.round(height * ratio)
        }

        canvas.width = width
        canvas.height = height
        ctx.drawImage(img, 0, 0, width, height)

        const imageData = ctx.getImageData(0, 0, width, height)
        const qrFn = typeof jsQR === 'function' ? jsQR : (jsQR as any)?.default || (window as any).jsQR
        if (typeof qrFn === 'function') {
          const code = qrFn(imageData.data, imageData.width, imageData.height, {
            inversionAttempts: 'attemptBoth',
          })
          if (code && code.data) {
            resolve(code.data)
            return
          }
        }
        reject(new Error('未能识别出二维码，请确保图片清晰且包含二维码内容'))
      }
      img.onerror = () => reject(new Error('图片加载失败，请检查文件格式'))
      img.src = e.target?.result as string
    }
    reader.onerror = () => reject(new Error('文件读取失败'))
    reader.readAsDataURL(file)
  })
}
