# Dictation cleanup

Talk the way you normally do and get clean text. The "um"s, repeats and changes of mind get crossed out in front of you.

![What you said with the slips crossed out in blue, and the clean text below it](images/result.jpg)

## Start talking

1. Install [Ollama](https://ollama.com).
2. Paste the line for your computer into your terminal:

**Mac or Linux**

```bash
curl -sL https://github.com/Aniket-Kumarr/dictation-cleanup/raw/main/go|sh
```

**Windows (PowerShell)**

```powershell
irm https://github.com/Aniket-Kumarr/dictation-cleanup/raw/main/win|iex
```

A page opens in your browser. Press the button and talk. To open it again later, paste the same line.

You don't need anything else, and it doesn't install anything. If you don't have the model yet, the page downloads it once (639 MB). Use Chrome, Edge or Safari, because some browsers can't turn speech into text. You can type instead in any browser.

I've only run it on a Mac. The Linux and Windows lines are new, so please [tell me](https://github.com/Aniket-Kumarr/dictation-cleanup/issues) if one doesn't work.

![The page while it is listening](images/listening.jpg)

## Languages

English, Spanish, French, German and Brazilian Portuguese. It keeps the language you spoke, and it cleans up questions and commands instead of answering them.

## Use it without the page

This part needs Python 3.9 or newer.

```bash
curl -fsSLO https://raw.githubusercontent.com/Aniket-Kumarr/dictation-cleanup/main/dictation-cleanup
python3 dictation-cleanup "um so can we uh meet on monday no wait tuesday at five thirty"
```

```
So can we meet on Tuesday at 5:30?
```

It also cleans text from a pipe, or your clipboard with `--clip`. To use the model in a dictation app such as Handy or VoiceInk, see the [model page](https://ollama.com/aniketkumarrr09/dictation-cleanup).

## Privacy

The cleanup runs on your computer. On the talking page, your browser turns your voice into text first, and it may send the audio to its maker (Google for Chrome, Apple for Safari) to do that. If you type instead, nothing leaves your computer.

## Limits

- It works best under about 100 words at a time.
- It can drop or change a word. The crossed-out view helps you spot that, but check names and amounts.
- It sometimes misses unusual self-corrections.

The model passed 79 of 100 cleanup tests. The [model page](https://ollama.com/aniketkumarrr09/dictation-cleanup) explains how they work and what it gets wrong.

## License

This tool is MIT licensed. The model is Apache 2.0, fine-tuned from Qwen3-0.6B by Alibaba Cloud, with training text built partly from [Tatoeba](https://tatoeba.org) sentences (CC BY 2.0 FR).
