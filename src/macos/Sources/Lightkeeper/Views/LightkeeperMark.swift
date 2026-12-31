import SwiftUI

// The menu bar tints template images for its background and selection state.
// Cache the three vector drawings so new scans only change which one we use.
enum LightkeeperMark {
  static let beacon = draw()
  static let dueSoon = draw(badge: .dot)
  static let unavailable = draw(badge: .warning)

  private enum Badge { case dot, warning }

  private static func draw(badge: Badge? = nil) -> NSImage {
    let image = NSImage(size: NSSize(width: 18, height: 18), flipped: true) { _ in
      guard let context = NSGraphicsContext.current?.cgContext else { return false }
      context.setStrokeColor(CGColor(gray: 0, alpha: 1))
      context.setFillColor(CGColor(gray: 0, alpha: 1))
      context.setLineWidth(1.55)
      context.setLineCap(.round)
      context.setLineJoin(.round)

      // Solid silhouettes keep the lantern and its beams legible at 18 pt.
      func fill(_ points: [CGPoint]) {
        context.addLines(between: points)
        context.closePath()
        context.fillPath()
      }
      fill([CGPoint(x: 5, y: 4), CGPoint(x: 9, y: 0.65), CGPoint(x: 13, y: 4)])
      for x in [6.0, 10.5] {
        context.fill(CGRect(x: x, y: 3.5, width: 1.5, height: 4.4))
      }
      context.fill(CGRect(x: 4.5, y: 7.5, width: 9, height: 1.5))
      fill([CGPoint(x: 6.3, y: 8.5), CGPoint(x: 11.7, y: 8.5),
        CGPoint(x: 13.6, y: 17), CGPoint(x: 4.4, y: 17)])
      context.saveGState()
      context.setBlendMode(.clear)
      context.setLineWidth(1.6)
      context.setLineCap(.butt)
      context.move(to: CGPoint(x: 4, y: 14.7))
      context.addLine(to: CGPoint(x: 14, y: 10.1))
      context.strokePath()
      context.restoreGState()
      fill([CGPoint(x: 0.5, y: 3.8), CGPoint(x: 4.5, y: 5.2),
        CGPoint(x: 4.5, y: 6.3), CGPoint(x: 0.5, y: 7.7)])
      if badge == nil {
        fill([CGPoint(x: 17.5, y: 3.8), CGPoint(x: 13.5, y: 5.2),
          CGPoint(x: 13.5, y: 6.3), CGPoint(x: 17.5, y: 7.7)])
      }

      switch badge {
      case .dot:
        context.fillEllipse(in: CGRect(x: 13.75, y: 1.5, width: 4, height: 4))
      case .warning:
        context.move(to: CGPoint(x: 16, y: 1.25))
        context.addLine(to: CGPoint(x: 16, y: 4.4))
        context.strokePath()
        context.fillEllipse(in: CGRect(x: 15, y: 6, width: 2, height: 2))
      case nil: break
      }
      return true
    }
    image.isTemplate = true
    return image
  }
}

struct MenuBarLabel: View {
  let image: NSImage
  let count: Int?
  let warning: String

  var body: some View {
    HStack(spacing: 3) {
      Image(nsImage: image).renderingMode(.template)
      Text(count.map(String.init) ?? "–").monospacedDigit()
    }
    .accessibilityElement(children: .ignore)
    .accessibilityLabel(count.map { "Lightkeeper, \($0) visible port" + ($0 == 1 ? "" : "s") }
      ?? "Lightkeeper, port count unavailable")
    .accessibilityValue(warning)
  }
}
