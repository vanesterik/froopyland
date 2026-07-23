![Froopyland](./froopyland.webp)

# Froopyland

**Froopyland** is a small command-line tool that features a TUI (Text User Interface) for browsing and exploring colors in a terminal. It is designed to be simple, fast, and easy to use, making it a quick draw tool in order to get that highlight or shade of color you are looking for when developing or designing.

## Motivation

More times than not, when developing frontend applications, I find myself needing to quickly find a shade, a highlight or an alternative based on a color I am using. I wanted to create a tool that would allow me to do this quickly and easily without having to open a browser or start an additional desktop application. With **Froopyland**, I can quickly find the color I need and copy it to my clipboard without any hassle - never leaving the terminal.

There are many color tools out there, like 0to255, ColorHexa, etc. and these are great tools, but they are not as quick and easy to use as I would like them to be. (And don't get me started on the logins and ads that some of these sites have.) Just a simple, quick, and easy to use tool that I can use in my terminal is all I need. So I created **Froopyland**.

## Name

The name **Froopyland** is an episode in the TV show *Rick and Morty*. In the episode, Rick takes Beth to one of his earlier creations, an artificially generated world called **Froopyland** which he created to sequester Beth, who clearly showed strong psychotic tendencies as a child, and protect their neighborhood. It sounds a bit bleak, but the episode is actually a very funny and entertaining one. The world is very colorful and vibrant, which is why I thought it would be a good name for this project.

## Installation

To install **Froopyland**, you can use the following methods:

### From Source

1. Clone the repository:
   ```bash
   git clone https://github.com/vanesterik/froopyland.git
   cd froopyland
   ```

2. Build the application:
   ```bash
   go build -o bin/froopyland .
   ```

3. Move the binary to a directory in your PATH:
   ```bash
   mv bin/froopyland /usr/local/bin/
   ```

### Using Go Install

If you have Go installed, you can use `go install`:
```bash
go install github.com/vanesterik/froopyland/cmd/cli@latest
```

This will install the `froopyland` binary in your Go bin directory. Make sure this directory is in your PATH.

## Usage

To run **Froopyland**, simply execute the following command in your terminal:
```bash
froopyland
```

![Screenshot](./screenshot.png)

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgements

- [Rick and Morty](https://rickandmorty.fandom.com/wiki/Froopyland) for the inspiration behind the name.
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) for the TUI framework used in this project.