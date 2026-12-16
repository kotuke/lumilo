// Restore the existing Ed25519 key without passing it on the command line.
import CryptoKit
import Foundation

func fail(_ message: String) -> Never {
    FileHandle.standardError.write(Data((message + "\n").utf8))
    exit(1)
}

guard CommandLine.arguments.count == 3,
      let file = try? String(contentsOfFile: CommandLine.arguments[1], encoding: .utf8),
      let pair = Data(base64Encoded: file.trimmingCharacters(in: .whitespacesAndNewlines)),
      pair.count == 64,
      let key = try? Curve25519.Signing.PrivateKey(rawRepresentation: pair.prefix(32)),
      let config = FileManager.default.contents(atPath: CommandLine.arguments[2]),
      let json = try? JSONSerialization.jsonObject(with: config) as? [String: Any],
      let updates = json["updates"] as? [String: Any],
      let trusted = updates["publicKey"] as? String,
      key.publicKey.rawRepresentation == pair.suffix(32),
      key.publicKey.rawRepresentation.base64EncodedString() == trusted
else { fail("The backup does not match the release public key.") }

// Use the same Keychain client as release.sh. Never update an existing item.
let user = NSUserName()
guard user.range(of: #"^[a-zA-Z0-9._-]+$"#, options: .regularExpression) != nil else {
    fail("Unsupported account name.")
}
func matchesStoredKey() throws -> Bool {
    let output = Pipe()
    let lookup = Process()
    lookup.executableURL = URL(fileURLWithPath: "/usr/bin/security")
    lookup.arguments = ["find-generic-password", "-a", user, "-s", "Syntha update key", "-w"]
    lookup.standardOutput = output
    lookup.standardError = FileHandle.nullDevice
    try lookup.run()
    let value = output.fileHandleForReading.readDataToEndOfFile()
    lookup.waitUntilExit()
    if lookup.terminationStatus == 44 { return false }
    guard lookup.terminationStatus == 0,
          String(data: value, encoding: .utf8)?.trimmingCharacters(in: .newlines) == pair.base64EncodedString()
    else { fail("Cannot verify the existing Keychain item. No key was replaced.") }
    return true
}

if try matchesStoredKey() { exit(0) }
let input = Pipe()
let tool = Process()
tool.executableURL = URL(fileURLWithPath: "/usr/bin/security")
tool.arguments = ["-i"]
tool.standardInput = input
tool.standardOutput = FileHandle.nullDevice
tool.standardError = FileHandle.nullDevice
try tool.run()
let command = "add-generic-password -a \(user) -s \"Syntha update key\" -w \(pair.base64EncodedString())\n"
input.fileHandleForWriting.write(Data(command.utf8))
input.fileHandleForWriting.closeFile()
tool.waitUntilExit()
guard tool.terminationStatus == 0, try matchesStoredKey() else { fail("Could not import the update key.") }
