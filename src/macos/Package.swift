// swift-tools-version: 5.10
import PackageDescription

let package = Package(
  name: "Lightkeeper", platforms: [.macOS(.v14)],
  targets: [
    .executableTarget(name: "Lightkeeper"),
    .testTarget(name: "LightkeeperTests", dependencies: ["Lightkeeper"]),
  ])
