#!/bin/sh
# Voice mode for dictation-cleanup, on Mac and Linux. It only needs Ollama and installs nothing.
#   curl -sL https://github.com/Aniket-Kumarr/dictation-cleanup/raw/main/go|sh
main() {
  port=${DICTATION_CLEANUP_PORT:-4860}; oport=${DICTATION_CLEANUP_OLLAMA_PORT:-11434}; ollama=http://127.0.0.1:$oport
  url=http://localhost:$port; [ "$oport" = 11434 ] || url="$url/?ollama=$oport"
  from=${DICTATION_CLEANUP_FROM:-https://raw.githubusercontent.com/Aniket-Kumarr/dictation-cleanup/main}
  say() { printf '%s\n' "$*"; }
  up() { curl -s -m 2 -o /dev/null "$ollama/api/version"; }
  show() { [ -n "$DICTATION_CLEANUP_QUIET" ] || { open "$url" || wslview "$url" || xdg-open "$url"; } >/dev/null 2>&1 || say "Open that link in Chrome."; }

  case $(curl -s -m 2 "http://localhost:$port/") in *"<title>Dictation cleanup"*) say "Voice mode is already on: $url"; show; return;; esac

  if ! up; then
    if [ -d /Applications/Ollama.app ]; then say "Opening Ollama..."; open -a Ollama
    elif command -v ollama >/dev/null; then say "Starting Ollama..."; nohup ollama serve </dev/null >/dev/null 2>&1 &
    else say "Voice mode needs Ollama. Get it free at https://ollama.com/download, then paste the line again."; return 1; fi
    n=0; until up; do n=$((n + 1)); [ $n -gt 30 ] && { say "Ollama didn't start. Open it yourself, then paste the line again."; return 1; }; sleep 1; done
  fi

  dir=$(mktemp -d) || return 1
  trap 'rm -rf "$dir"' EXIT; trap 'exit 0' INT TERM HUP
  curl -fsL -m 60 "$from/voice.html" -o "$dir/index.html" || { say "Couldn't get the page. Check your internet, then paste the line again."; return 1; }

  say ""; say "Voice mode is on: $url"; say "Use Chrome or Safari. Keep this window open, and press Ctrl+C when you're done."
  (sleep 1; show) &
  if perl -MIO::Socket::INET -e 1 2>/dev/null; then
    perl -MIO::Socket::INET -e '
      my ($port, $file) = @ARGV; local $/; open my $f, "<:raw", $file or die; my $page = <$f>; $/ = "\n"; $SIG{CHLD} = "IGNORE";
      my $s = IO::Socket::INET->new(LocalAddr => "127.0.0.1", LocalPort => $port, Listen => 20, ReuseAddr => 1) or die "Port $port is busy. Close whatever is using it, then paste the line again.\n";
      while (1) {
        my $c = $s->accept or next; next if fork;
        alarm 5; my $line = <$c> // ""; while (my $h = <$c>) { last if $h =~ /^\r?\n$/ }
        my ($code, $body) = $line =~ m{^GET /(\?\S*)? } ? ("200 OK", $page) : ("404 Not Found", "");
        print $c "HTTP/1.1 $code\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: " . length($body) . "\r\nCache-Control: no-store\r\nConnection: close\r\n\r\n$body"; close $c; exit }' "$port" "$dir/index.html"
  elif command -v python3 >/dev/null; then python3 -m http.server "$port" --bind 127.0.0.1 --directory "$dir" >/dev/null 2>&1
  else say "This computer has neither Perl nor Python, so the page can't open."; return 1; fi
}
main
