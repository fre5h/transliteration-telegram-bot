# Transliteration Telegram Bot

[![Build Status](https://img.shields.io/github/actions/workflow/status/fre5h/transliteration-telegram-bot/ci.yml?branch=main&style=flat-square)](https://github.com/fre5h/transliteration-telegram-bot/actions?query=workflow%3ACI+branch%3Amain+)

This is a source code of [https://t.me/transliteration_ua_bot](https://t.me/transliteration_ua_bot)

This bot transliterates Ukrainian text into Latin by [rules](https://zakon.rada.gov.ua/laws/show/55-2010-%D0%BF#Text) of the Cabinet of Ministers of Ukraine №55 dated January 27, 2010.

The bot runs as an AWS Lambda behind a Function URL, and receives updates through a Telegram webhook.

## Requirements

* GO >= 1.27
* [Transliteration GO library](https://github.com/fre5h/transliteration-go)

## Build

```sh
make test
make aws_lambda              # archive.zip with the bootstrap binary (linux/arm64)
make aws_lambda ARCH=amd64   # the same for an x86_64 function
```

## Example

![example](https://github.com/fre5h/transliteration-telegram-bot/blob/main/example.gif)

> 🧠 Fully written by humans
