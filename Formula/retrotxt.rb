class Retrotxt < Formula
  desc "Convert and display legacy text files and ANSI art on modern terminals"
  homepage "https://github.com/bengarrett/retrotxtgo"
  url "https://github.com/bengarrett/retrotxtgo/archive/refs/tags/v1.2.6.tar.gz"
  sha256 "535919d163cb30b8eaa558335e02d2983eda6c668b9943201a8653117d0ef0e0"
  version "1.2.6"
  license "LGPL-3.0-only"

  @commit = "9cea8b5aed765391fdef01e6560d4f98770b2f68"
  @build_date = "2026-12-11T18:48:32+11:00"

  livecheck do
    url :stable
    strategy :github_latest
  end

  depends_on "go" => :build

  def install
    system "go", "build", *std_go_args(ldflags: "-s -w -X main.version=#{version} -X main.commit=#{self.class.instance_variable_get('@commit')} -X main.date=#{self.class.instance_variable_get('@build_date')}")
  end

  test do
    assert_match "retrotxt", shell_output("#{bin}/retrotxt --version")
  end
end
