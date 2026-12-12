class Lugotui < Formula
  desc "Declarative TUI framework for Go and Lua with reactive rendering, hot reload, rich widgets, AI-agent tooling and zero CGO"
  homepage "https://vintlgvard.github.io/LugoTUI/"
  version "0.5.0"
  license "MPL-2.0"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/VintlGvard/LugoTUI/releases/download/v0.5.0/lugotui_v0.5.0_macos_arm64.tar.gz"
      sha256 "9176ed248b7d320a5cb82d93e2de67e8355e2d22b713fdea7e853e034d9e211d"
    else
      url "https://github.com/VintlGvard/LugoTUI/releases/download/v0.5.0/lugotui_v0.5.0_macos_amd64.tar.gz"
      sha256 "6537101ec679a76860600a4cc854b167b0dff898d24da2d5a0a949ca39044eff"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/VintlGvard/LugoTUI/releases/download/v0.5.0/lugotui_v0.5.0_linux_arm64.tar.gz"
      sha256 "548cabf269172783c7f7f2c5302079faa1db15119a7aa669048d01201ff65b08"
    else
      url "https://github.com/VintlGvard/LugoTUI/releases/download/v0.5.0/lugotui_v0.5.0_linux_amd64.tar.gz"
      sha256 "cedde32284d8ca3871e10b9b37594e2d350875a864af730f8dd1cc5df4921b2e"
    end
  end

  def install
    bin.install "lugotui"
    pkgshare.install "demo.lua", "LICENSE", "NOTICE", "README.md"
  end

  test do
    assert_match "lugotui v0.5.0", shell_output("#{bin}/lugotui --version")
    system "#{bin}/lugotui", "--check"
    system "#{bin}/lugotui", "--app", "#{pkgshare}/demo.lua", "--check"
  end
end
