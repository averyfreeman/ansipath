{
  lib,
  buildGoModule,
}:

buildGoModule rec {
  pname = "ansipath";
  version = "0.4.1";

  src = ./.;

  vendorHash = null;
  ldflags = [
    "-s"
    "-w"
  ];

  postInstall = ''
    install -Dm644 man/man1/ansipath.1 "$out/share/man/man1/ansipath.1"
  '';

  meta = {
    description = "A colorized diagnostic view of shell PATH entries";
    homepage = "https://github.com/averyfreeman/ansipath";
    license = lib.licenses.gpl3Only;
    mainProgram = "ansipath";
    platforms = lib.platforms.unix;
  };
}
