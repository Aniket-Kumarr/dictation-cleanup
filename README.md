# Dictation cleanup

Talk the way you normally do and get clean text. The "um"s, repeats and changes of mind get crossed out in front of you.

![What you said with the slips crossed out in blue, and the clean text below it](images/result.jpg)

## Start talking

1. Install [Ollama](https://ollama.com) and open it.
2. Paste this into your terminal:

```bash
curl -fsSLO https://raw.githubusercontent.com/Aniket-Kumarr/dictation-cleanup/main/dictation-cleanup && python3 dictation-cleanup speak
```

A page opens in your browser. The first time, it downloads the model (639 MB). Then press the button and talk.

Use Chrome or Safari, because some browsers can't turn speech into text. You can type instead in any browser. To open the page again later, run `python3 dictation-cleanup speak` from the same folder.

It needs Python 3.9 or newer and nothing else. I've only run it on a Mac. It should work on Windows and Linux too, so please tell me if it doesn't.

![The page while it is listening](images/listening.jpg)

## Languages

English, Spanish, French, German and Brazilian Portuguese. It keeps the language you spoke, and it cleans up questions and commands instead of answering them.

## Use it without the page

```bash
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
