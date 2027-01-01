import Foundation

func fileSizeLabel(_ bytes: Int64) -> String {
  guard bytes >= 1000 else { return "\(bytes) B" }
  var value = Double(bytes)
  for unit in ["KB", "MB", "GB", "TB", "PB", "EB"] {
    value /= 1000
    if value < 999.5 {
      let digits = value < 10 ? 1 : 0
      return value.formatted(.number.precision(.fractionLength(digits))) + " " + unit
    }
  }
  return "\(bytes) B"
}

struct FolderSize: Decodable {
  let bytes: Int64
  let files: Int
  let partial: Bool

  var label: String {
    let count = files == 1 ? "1 file" : "\(files.formatted()) files"
    return "\(fileSizeLabel(bytes)) · \(count)" + (partial ? " · partial" : "")
  }
}

enum ProjectSizeResult {
  case measured(FolderSize)
  case failed(String)
}

extension Store {
  func measureFolder(_ path: String) {
    guard measuringProject == nil else { return }
    if snapshot?.source == "demo" {
      projectSizes[path] = .measured(FolderSize(bytes: 273_000_000, files: 3246, partial: false))
      return
    }
    measuringProject = path
    DispatchQueue.global(qos: .utility).async {
      let result = Result {
        let data = try WorkspaceClient.run(["projects", "size", path, "--json"])
        return try JSONDecoder().decode(FolderSize.self, from: data)
      }
      DispatchQueue.main.async { [weak self] in
        guard let self else { return }
        self.measuringProject = nil
        switch result {
        case .success(let size): self.projectSizes[path] = .measured(size)
        case .failure(let error): self.projectSizes[path] = .failed(error.localizedDescription)
        }
      }
    }
  }
}
