
# ASCII Art

**A Go CLI tool for transforming plain text into ASCII art.**

ASCII Art is a command-line application written in Go that converts input text into visual ASCII representations using predefined banner templates.

The project focuses on developing practical Go programming skills, particularly file system operations, file reading, string manipulation, and handling edge cases such as new lines, special characters, and empty input.

---

## Project Overview

ASCII Art allows users to generate stylized text directly from the command line using different ASCII art banner formats.

The application reads banner templates from files, processes user input, and produces the corresponding ASCII art output in the terminal.

Beyond text conversion, the project explores how to build reliable command-line applications in Go while handling different input conditions and potential errors.

---

## Features

- **Text-to-ASCII Conversion:** Transform regular text into ASCII art.
- **Multiple Banner Templates:** Generate output using available banner styles.
- **File System Operations:** Read and process banner template files.
- **Newline Handling:** Process input containing newline characters.
- **Special Character Handling:** Handle supported special characters correctly.
- **Input Validation:** Handle empty or invalid input.
- **Error Handling:** Manage file access and processing errors.

---

## How It Works

1. The user provides text through the command line.
2. The application receives and validates the input.
3. The selected banner template is read from the file system.
4. The application processes the input character by character.
5. The corresponding ASCII representations are assembled.
6. The generated output is displayed in the terminal.

---

## Technology Stack

| Category | Technology |
|---|---|
| Programming Language | Go (Golang) |
| File Handling | Go `os` and `io` packages |
| String Processing | Go `strings` and `strconv` packages |
| Input and Output | Go standard library |
| Version Control | Git and GitHub |

---

## Getting Started

### Prerequisites

- Go installed on your computer.
- Git installed.
- Access to a terminal or command-line interface.

### Clone the Repository

```bash
git clone https://github.com/realjeffvictor/ascii-art.git
```

### Navigate into the Project

```bash
cd ascii-art
```

### Run the Application

```bash
go run .
```

Provide your input according to the application's command-line interface.

---

## Example

An example of the expected transformation:

**Input:**

```text
Hello
```

**Output:**

```text
 _   _      _ _       
| | | | ___| | | ___  
| |_| |/ _ \ | |/ _ \ 
|  _  |  __/ | | (_) |
|_| |_|\___|_|_|\___/
```

*The output above is illustrative. Actual output depends on the selected banner template.*

---

## Learning Objectives

This project provides practical experience with:

- Go programming fundamentals.
- Reading files using Go's file system APIs.
- Working with directories and file paths.
- Processing strings and character data.
- Understanding ASCII character representations.
- Handling newline characters.
- Managing special characters and edge cases.
- Implementing input validation.
- Writing reliable command-line applications.
- Handling errors using Go's standard error-handling patterns.

---

## Project Purpose

ASCII Art was developed as a practical Go programming exercise to strengthen my understanding of file handling, string manipulation, input processing, and command-line application development.

The project demonstrates how Go's standard library can be used to build functional tools while developing the habit of considering edge cases and writing reliable code.

---

## Author

**Victor Isaac**

- LinkedIn: [Victor Isaac](https://www.linkedin.com/in/victoronjefuisaac)
- GitHub: [realjeffvictor](https://github.com/realjeffvictor)
- Portfolio: [realjeffvictor.github.io](https://realjeffvictor.github.io)

---

**Built with Go.**
