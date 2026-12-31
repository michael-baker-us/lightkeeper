import AppKit

let folder = URL(fileURLWithPath: CommandLine.arguments[1])
for size in [16, 32, 128, 256, 512] {
  for scale in 1...2 {
    let n = size * scale
    let bitmap = NSBitmapImageRep(
      bitmapDataPlanes: nil, pixelsWide: n, pixelsHigh: n, bitsPerSample: 8, samplesPerPixel: 4,
      hasAlpha: true, isPlanar: false, colorSpaceName: .deviceRGB, bytesPerRow: 0, bitsPerPixel: 0)!
    let ctx = NSGraphicsContext(bitmapImageRep: bitmap)!
    NSGraphicsContext.saveGraphicsState()
    NSGraphicsContext.current = ctx
    ctx.cgContext.scaleBy(x: CGFloat(n) / 1024, y: CGFloat(n) / 1024)
    let tile = NSBezierPath(
      roundedRect: NSRect(x: 100, y: 100, width: 824, height: 824), xRadius: 182, yRadius: 182)
    let colors = [
      NSColor(srgbRed: 0.71, green: 0.61, blue: 1, alpha: 1),
      NSColor(srgbRed: 0.41, green: 0.26, blue: 0.86, alpha: 1),
      NSColor(srgbRed: 0.23, green: 0.13, blue: 0.58, alpha: 1),
    ]
    NSGradient(colors: colors)!.draw(in: tile, angle: -58)
    NSColor.white.set()
    let ring = NSBezierPath(ovalIn: NSRect(x: 270, y: 270, width: 484, height: 484))
    ring.lineWidth = 44
    ring.stroke()
    ring.addClip()
    NSRect(x: 240, y: 240, width: 272, height: 544).fill()
    NSGraphicsContext.restoreGraphicsState()
    let file = "icon_\(size)x\(size)" + (scale == 2 ? "@2x" : "") + ".png"
    try bitmap.representation(using: .png, properties: [:])!.write(
      to: folder.appendingPathComponent(file))
  }
}
