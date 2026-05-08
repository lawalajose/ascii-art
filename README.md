# 🎨 ascii-art

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go&logoColor=white)
![Algorithm](https://img.shields.io/badge/Algorithm-20%25-FF6B6B?style=flat&logo=thealgorithms&logoColor=white)
![Standard Library](https://img.shields.io/badge/Dependencies-Standard%20Library%20Only-00ADD8?style=flat&logo=go&logoColor=white)
![Status](https://img.shields.io/badge/Status-Completed-brightgreen?style=flat)

> A CLI program that receives a string as an argument and outputs it as a graphic representation using ASCII characters — time to write big.

---

## 📋 Table of Contents

* [About the Project](#-about-the-project)
* [Features](#-features)
* [Tech Stack](#-tech-stack)
* [Project Structure](#-project-structure)
* [Banner Format](#-banner-format)
* [Getting Started](#-getting-started)
  * [Prerequisites](#prerequisites)
  * [Installation](#installation)
  * [How to Run](#how-to-run)
* [Usage](#-usage)
* [Allowed Packages](#-allowed-packages)
* [Learning Outcomes](#-learning-outcomes)
* [Authors](#-authors)

---

## 📖 About the Project

**ascii-art** is a command-line tool that takes a string input and renders it as large ASCII art using predefined banner styles. Each character in the input is mapped to an 8-line tall ASCII graphic, producing visually striking text output in the terminal.

The program handles all printable ASCII characters including letters, numbers, spaces, special characters, and newline sequences (`\n`).

**Why it was built:**

* To practice data manipulation and file parsing in Go
* To work with Go's file system (`fs`) API
* To understand how ASCII character sets and banner templates are structured
* To build a fun, visual CLI tool from scratch

---

## ✨ Features

* **Full ASCII Character Support** — handles letters, numbers, spaces, and special characters.
* **Newline Handling** — supports `\n` sequences within the input string to produce multi-line output.
* **Multiple Banner Styles** — choose from `standard`, `shadow`, and `thinkertoy` graphic templates.
* **8-Line Character Height** — every character is rendered across 8 vertical lines for consistency.
* **Empty String Handling** — gracefully handles empty inputs and lone `\n` characters.
* **No External Dependencies** — built strictly with Go's standard library.

---

## 🛠 Tech Stack

| Technology     | Role          | Details                                              |
| -------------- | ------------- | ---------------------------------------------------- |
| **Go**         | Core Language | Argument parsing, file reading, string rendering     |
| **Algorithms** | Logic         | ASCII mapping, line-by-line character reconstruction |

---

## 📁 Project Structure

```
ascii-art/
├── main.go              # Entry point — parses input and triggers rendering
├── internal
│   ├── ascii.go             # Core logic — reads banner files and maps characters
│   ├── ascii_test.go        # Unit tests for rendering functions
├── banners/
│   ├── standard.txt     # Standard ASCII banner template
│   ├── shadow.txt       # Shadow ASCII banner template
│   └── thinkertoy.txt   # Thinkertoy ASCII banner template
└── README.md
└── go.mod
```

---

## 🖼 Banner Format

Each banner file follows a strict format:

* Every character has a **height of 8 lines**.
* Characters are **separated by a newline** `\n`.
* The files cover all printable ASCII characters starting from **space (32)** to **tilde (126)**.

**Example — `' '`, `'!'` and `'"'` (dots represent spaces):**

```
......    ._..    ._._..
......    |.|.    (.|.).
......    |.|.    .V.V..
......    |.|.    ......
......    |_|.    ......
......    (_).    ......
......    ....    ......
......    ....    ......
```

---

## 🚀 Getting Started

### Prerequisites

Make sure you have installed:

* **Go 1.21+** — [https://golang.org/dl/](https://golang.org/dl/)

Verify your Go installation:

```bash
go version
```

---

### Installation

**1. Clone the repository:**

```bash
git clone https://acad.learn2earn.ng/git/lajose/ascii-art.git
```

**2. Navigate into the project:**

```bash
cd ascii-art
```

---

### How to Run

```bash
go run . "<your text>"
```

To use a specific banner style:

```bash
go run . "<your text>" <banner>
```

Where `<banner>` is one of: `standard`, `shadow`, `thinkertoy`.

---

## 💻 Usage

**Empty string:**

```bash
$ go run . "" | cat -e
$
```

**Newline only:**

```bash
$ go run . "\n" | cat -e
$
$
```

**Simple word:**

```bash
$ go run . "hello" | cat -e
 _              _   _          $
| |            | | | |         $
| |__     ___  | | | |   ___   $
|  _ \   / _ \ | | | |  / _ \  $
| | | | |  __/ | | | | | (_) | $
|_| |_|  \___| |_| |_|  \___/  $
                               $
                               $
```

**Mixed case:**

```bash
$ go run . "HeLlO" | cat -e
 _    _          _        _    ____   $
| |  | |        | |      | |  / __ \  $
| |__| |   ___  | |      | | | |  | | $
|  __  |  / _ \ | |      | | | |  | | $
| |  | | |  __/ | |____  | | | |__| | $
|_|  |_|  \___| |______| |_|  \____/  $
                                      $
                                      $
```

**With spaces:**

```bash
$ go run . "Hello There" | cat -e
 _    _          _   _                 _______   _                           $
| |  | |        | | | |               |__   __| | |                          $
| |__| |   ___  | | | |   ___            | |    | |__     ___   _ __    ___  $
|  __  |  / _ \ | | | |  / _ \           | |    |  _ \   / _ \ | '__|  / _ \ $
| |  | | |  __/ | | | | | (_) |          | |    | | | | |  __/ | |    |  __/ $
|_|  |_|  \___| |_| |_|  \___/           |_|    |_| |_|  \___| |_|     \___| $
                                                                             $
                                                                             $
```

**With numbers and letters:**

```bash
$ go run . "1Hello 2There" | cat -e
     _    _          _   _                         _______   _                           $
 _  | |  | |        | | | |                ____   |__   __| | |                          $
/ | | |__| |   ___  | | | |   ___         |___ \     | |    | |__     ___   _ __    ___  $
| | |  __  |  / _ \ | | | |  / _ \          __) |    | |    |  _ \   / _ \ | '__|  / _ \ $
| | | |  | | |  __/ | | | | | (_) |        / __/     | |    | | | | |  __/ | |    |  __/ $
|_| |_|  |_|  \___| |_| |_|  \___/        |_____|    |_|    |_| |_|  \___| |_|     \___| $
                                                                                         $
                                                                                         $
```

**With inline newline `\n`:**

```bash
$ go run . "Hello\nThere" | cat -e
 _    _          _   _          $
| |  | |        | | | |         $
| |__| |   ___  | | | |   ___   $
|  __  |  / _ \ | | | |  / _ \  $
| |  | | |  __/ | | | | | (_) | $
|_|  |_|  \___| |_| |_|  \___/  $
                                $
                                $
 _______   _                           $
|__   __| | |                          $
   | |    | |__     ___   _ __    ___  $
   | |    |  _ \   / _ \ | '__|  / _ \ $
   | |    | | | | |  __/ | |    |  __/ $
   |_|    |_| |_|  \___| |_|     \___| $
                                       $
                                       $
```

---

## 🧪 Testing

Unit tests are included to validate rendering across all character types and edge cases.

```bash
go test ./...
```

---

## 📦 Allowed Packages

Only Go **standard library** is used:

```
os
fmt
strings
bufio
log
```

No third-party dependencies.

---

## 🎓 Learning Outcomes

This project helps you understand:

* **Go File System API**
  * Reading and parsing banner files with `os` and `bufio`
* **Data Manipulation in Go**
  * Mapping characters to multi-line ASCII representations
* **String Processing**
  * Handling special sequences like `\n`, spaces, and special characters
* **Algorithmic Thinking**
  * Building a character-to-graphic rendering engine line by line
* **Unit Testing in Go**
  * Writing and running tests with the `testing` package

---

## 👥 Authors

**Ajose Lawal** — [@lajose](https://acad.learn2earn.ng/git/lajose)

---