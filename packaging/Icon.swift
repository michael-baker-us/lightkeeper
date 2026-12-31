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
      NSColor(srgbRed: 0.53, green: 0.46, blue: 1, alpha: 1),
      NSColor(srgbRed: 0.29, green: 0.22, blue: 0.78, alpha: 1),
      NSColor(srgbRed: 0.085, green: 0.07, blue: 0.32, alpha: 1),
    ]
    NSGradient(colors: colors)!.draw(in: tile, angle: -72)
    tile.addClip()
    func polygon(_ points: [CGPoint], _ color: NSColor) {
      let shape = NSBezierPath()
      shape.move(to: points[0])
      for point in points.dropFirst() { shape.line(to: point) }
      shape.close()
      color.setFill()
      shape.fill()
    }
    let glow = NSColor(srgbRed: 1, green: 0.84, blue: 0.48, alpha: 1)
    let light = NSColor(srgbRed: 1, green: 0.95, blue: 0.76, alpha: 1)
    let shadow = NSColor(srgbRed: 0.79, green: 0.82, blue: 1, alpha: 1)
    let lamp = CGPoint(x: 512, y: 631)
    NSGradient(starting: glow.withAlphaComponent(0.55),
      ending: glow.withAlphaComponent(0))!.draw(fromCenter: lamp, radius: 32,
        toCenter: lamp, radius: 340, options: [.drawsBeforeStartingLocation])
    for side: CGFloat in [-1, 1] {
      let beam = NSBezierPath()
      beam.move(to: lamp)
      beam.line(to: CGPoint(x: 512 + side * 440, y: 790))
      beam.line(to: CGPoint(x: 512 + side * 440, y: 472))
      beam.close()
      NSGradient(starting: light.withAlphaComponent(0.82), ending: glow.withAlphaComponent(0.04))!
        .draw(in: beam, angle: side > 0 ? 0 : 180)
    }

    // The diagonal opening matches the menu bar silhouette.
    polygon([CGPoint(x: 392, y: 700), CGPoint(x: 512, y: 800), CGPoint(x: 632, y: 700)], .white)
    polygon([CGPoint(x: 512, y: 800), CGPoint(x: 632, y: 700), CGPoint(x: 535, y: 700)], shadow)
    light.setFill()
    NSBezierPath(roundedRect: NSRect(x: 469, y: 582, width: 86, height: 98),
      xRadius: 20, yRadius: 20).fill()
    NSColor.white.setFill()
    for x: CGFloat in [421, 573] {
      NSRect(x: x, y: 562, width: 30, height: 138).fill()
    }
    NSBezierPath(roundedRect: NSRect(x: 377, y: 524, width: 270, height: 44),
      xRadius: 16, yRadius: 16).fill()
    polygon([CGPoint(x: 429, y: 525), CGPoint(x: 595, y: 525),
      CGPoint(x: 606, y: 466), CGPoint(x: 391, y: 362)], .white)
    polygon([CGPoint(x: 373, y: 279), CGPoint(x: 621, y: 399),
      CGPoint(x: 657, y: 241), CGPoint(x: 365, y: 241)], .white)
    polygon([CGPoint(x: 552, y: 525), CGPoint(x: 595, y: 525),
      CGPoint(x: 606, y: 466), CGPoint(x: 565, y: 446)], shadow)
    polygon([CGPoint(x: 577, y: 378), CGPoint(x: 621, y: 399),
      CGPoint(x: 657, y: 241), CGPoint(x: 600, y: 241)], shadow)
    NSColor.white.setFill()
    NSBezierPath(roundedRect: NSRect(x: 317, y: 222, width: 390, height: 40),
      xRadius: 20, yRadius: 20).fill()
    NSGraphicsContext.restoreGraphicsState()
    let file = "icon_\(size)x\(size)" + (scale == 2 ? "@2x" : "") + ".png"
    try bitmap.representation(using: .png, properties: [:])!.write(
      to: folder.appendingPathComponent(file))
  }
}
