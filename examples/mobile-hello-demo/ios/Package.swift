// swift-tools-version:5.9
import PackageDescription

let package = Package(
    name: "HelloUI",
    platforms: [.iOS(.v17), .macOS(.v14)],
    products: [.library(name: "HelloUI", targets: ["HelloUI"])],
    targets: [.target(name: "HelloUI", path: "Sources/HelloUI")]
)
