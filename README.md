# 📋 Clipboard Logger (Go)

A simple program to monitor clipboard changes in **real-time** and save them into a log file.
Built with **Go** and the [`atotto/clipboard`](https://github.com/atotto/clipboard) library.

---

## ✨ Features

- Monitors clipboard every 500ms.
- Logs clipboard changes into `log.txt`.
- Each log entry is timestamped.
- Prevents duplicate entries (only logs when clipboard content changes).
- Supports _quoted string_ logging (`%q`) to safely handle special characters.

---

## 📦 Installation

1. Clone this repository:

   ```bash
   git clone https://github.com/rifqiaz06/clipboard-logger-go.git
   cd clipboard-logger-go
   ```

2. Install dependency:

   ```bash
   go get github.com/atotto/clipboard
   ```

3. Build the project:

   ```bash
   go build -o clipboard-logger main.go
   ```

---

## ▶️ Usage

Run the compiled binary:

```bash
./clipboard-logger
```

Terminal output:

```
Starting clipboard monitoring...
Press Ctrl+C to stop
Clipboard changed
Clipboard changed
...
```

Clipboard content will automatically be saved into `log.txt` in the same directory.

---

## 📂 Example Output (`log.txt`)

```
{2025-09-10 01:23:45} "Hello World"
{2025-09-10 01:23:50} "https://github.com/"
{2025-09-10 01:24:10} "Some text with\nnewline"
```

---

## ⚠️ Notes

- This program only monitors **text clipboard** (does not support images/files).
- Make sure you have write permissions for `log.txt` in the working directory.
- Tested on **Linux & Windows**. macOS should work as well since `atotto/clipboard` supports it.
