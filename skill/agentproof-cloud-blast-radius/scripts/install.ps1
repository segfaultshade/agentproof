# Install AgentProof latest release on Windows, verified against SHA256SUMS.txt
$base = "https://github.com/segfaultshade/agentproof/releases/latest/download"
Invoke-WebRequest "$base/agentproof-windows-amd64.exe" -OutFile agentproof.exe
Invoke-WebRequest "$base/SHA256SUMS.txt" -OutFile SHA256SUMS.txt
$expected = (Select-String "agentproof-windows-amd64.exe" SHA256SUMS.txt).Line.Split(" ")[0]
$actual = (Get-FileHash agentproof.exe -Algorithm SHA256).Hash.ToLower()
if ($expected -ne $actual) { throw "SHA256 mismatch" }
.\agentproof.exe --version
