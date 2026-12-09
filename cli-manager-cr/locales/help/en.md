<!--
DariTerm help (the [Help] window next to Settings, D155). To change the text, edit only this file and ko.md.
Format: each "## Title {#id}" is one topic. The id must be the same in every language (Settings links to topics by id).
Allowed markup: ### subheading, paragraphs, "- " lists, "1. " numbered lists, tables (| a | b |), "> " notes, **bold**, `code`, ``` code blocks.
A "Q: question" line and the answer lines right below it (up to a blank line) make one question card (FAQ).
A "![caption](file.png)" line is a picture: locales/help/img/<lang>/file (falls back to en → ko; skipped if missing). Retake pictures with `npm run help:capture` in frontend.
Per-OS text (D210): from a "::: win" or "::: mac" line to a ":::" line shows only on that OS (table rows and topic titles too). On a Mac, Ctrl+… shortcuts are shown with ⌘ symbols — write a real Ctrl that goes to the shell as [[Ctrl+C]] (Windows "Ctrl+C", Mac "⌃C"). Mac figures: img/<lang>/mac/file (falls back to the normal figure).
-->

## First launch {#start}

::: win
DariTerm is a terminal app for people who work on servers. It puts SSH, Telnet, serial devices and this PC's terminals (cmd, PowerShell, WSL) in one window with tabs and split panes, and keeps server passwords and keys encrypted on this PC only.
:::
::: mac
DariTerm is a terminal app for people who work on servers. It puts SSH, Telnet, serial devices and this Mac's terminal (zsh etc.) in one window with tabs and split panes, and keeps server passwords and keys encrypted on this Mac only. For what differs on a Mac, see → Using DariTerm on a Mac.
:::

The first launch has four steps.

1. **Language** — pick one of 10 languages. You can change it later in Settings > Appearance > Language.
2. **Usage** — Personal (free, no time limit) or Business (license after a 30-day evaluation).
3. **Create an app lock password** — at least 8 characters. Server passwords and keys are encrypted with it. It is never sent anywhere.
4. **Save the recovery code** — the 24-character code is shown **only once**. It is the only way back if you forget the password, so keep it somewhere safe.

::: win
> If this PC used PuTTY, SecureCRT or Xshell, DariTerm offers to import the saved sessions (→ Import).
:::
::: mac
> If you have SecureCRT sessions or a `~/.ssh/config`, DariTerm offers to import them (→ Import).
:::

Only one DariTerm runs at a time. Starting it again while it is open brings the open window to the front instead of starting a second copy — two copies editing the same server list and vault at once would erase each other's changes. Use tabs and split panes for more views.

::: mac
## Using DariTerm on a Mac {#mac}

The Mac version (Apple Silicon) has the same features as the Windows version; only keys and a few behaviors follow macOS.

### Install and first launch
1. Unzip the downloaded `DariTerm-<version>-macos-arm64.zip` and drag **DariTerm** into the **Applications** folder.
2. This build is not notarized by Apple yet, so the first launch shows a "cannot be opened" warning. Click [Open Anyway] at the bottom of **System Settings > Privacy & Security**; it will not ask again.
   - Or run `xattr -dr com.apple.quarantine /Applications/DariTerm.app` in Terminal.
3. Update the same way: download the new zip from the release page and replace the app (the Mac version does not check for updates by itself). Your servers and vault live outside the app (`~/Library/Application Support/DariTerm/data`) and are kept.

### Keys
- App shortcuts use **⌘** where Windows uses Ctrl: ⌘K Quick connect, ⇧⌘F Find, ⇧⌘S file panel, and so on (→ Keyboard shortcuts).
- **⌃ (Control)** goes to the server as before: ⌃C interrupt, ⌃R history search, ⌃D exit. Only ⌃Tab switches tabs.
- Terminal: ⌘C copy, ⌘V paste, ⌥⌘V paste image, ⌘A select all. ⌘-click opens links; ⌘-scroll also changes the font size.
- Delete in the server list and file list with **⌘⌫**; select several with ⌘-click and ⇧-click.
- Menu bar: ⌘Q quit (asks first if sessions are connected), ⌘H hide, ⌘M minimize, ⌃⌘F full screen.
- When you set a shortcut, press ⌘ as well. Settings shared with Windows through git sync show the matching keys on each side.

### Differences from Windows
- **Local terminal**: starts your default shell (zsh etc.) as a login shell, with the same PATH as Terminal (Homebrew included).
- **Vault unlock**: Settings > Security > **Unlock with macOS Keychain**. After you replace the app with a new download, Keychain may ask for access again — click [Always Allow].
- **Auto-lock**: follows idle time and the Mac screen lock (⌃⌘Q).
- **Notifications**: output trigger notifications go to the macOS Notification Center. macOS asks for permission the first time; change it later in System Settings > Notifications > DariTerm.
- **Import**: SecureCRT, `~/.ssh/config`, Xshell export files (.xts) and AWS. PuTTY sessions exist only on Windows and are not read.
- **SSH agent**: uses the keys in the macOS ssh-agent (`SSH_AUTH_SOCK`) — `ssh-add --apple-use-keychain ~/.ssh/id_ed25519`.
- **Data folder**: `~/Library/Application Support/DariTerm/data` (shown in Settings > About).

:::

## A tour of the window {#screen}

- **Top-left icons**: show/hide the server list, Macros & snippets, type into all panes, Settings, **Help** (this window).
- **Sidebar**: the server list on top (Favorites, Recent and Servers sections) and Macros & snippets below. Drag the border between them to change the height; drag the sidebar's right edge to change its width.
- **Tab bar**: open connections. The current tab has a color bar on top (the server color, or blue). Tabs split into several panes show a pane-count badge.
- **Pane header**: server name and target. If port forwarding is set, a `⇄ N` button appears. The `↑1.2 K ↓34 M` before the buttons on the right is this session's **traffic** (↑ sent = input, ↓ received = output, since the session opened), updated every second. It is hidden when the pane is narrow.
- **Status bar**: the current pane's connection state and duration, usage type, the macro recording badge, and "Unlocked" at the far right (click to lock now).

![Main window — server list and macros & snippets in the sidebar](screen.png)

## Adding servers {#servers}

1. **[Add server]** in the sidebar (or right-click a folder > Add server here).
2. **General** tab: protocol (SSH/Telnet/Serial/Local), display name, address, port, user name, folder, tags, environment, color, notes.
   - Typing `user@10.0.0.11:22` in the address box splits it into user, address and port.
   - Setting the **environment** to "Production" draws a red border and asks again before dangerous commands.
   - A server without its own color/environment **inherits the folder's**.
3. **Sign-in** tab (SSH): password / key file / SSH agent / ask every time. Choose "Shared account" to use the same account as other servers.
4. **Advanced** tab: jump server, proxy, agent forwarding, keep session (tmux), command after connecting, encoding, terminal type, keepalive.
5. **Port forwarding** tab (SSH) and **Automation** tab (login script and this server's output triggers).
6. **[Save]** or **[Save and connect]**.

![Server editor > General tab](servers.png)

::: win
Drag servers to move them between folders, or select several with Ctrl/Shift to move or delete them together. Click the Favorites/Recent titles to collapse those sections.
:::
::: mac
Drag servers to move them between folders, or select several with ⌘/⇧-click to move or delete them together (delete with ⌘⌫). Click the Favorites/Recent titles to collapse those sections.
:::

## Connecting {#connect}

- **Double-click** a server in the sidebar, or right-click > Open new / Open beside / Open below.
- **Ctrl+K** (Quick connect): type part of a name or IP and press Enter. Unsaved servers connect directly as `user@host:port`.
- Type `>` in Quick connect for commands: new local terminal, open settings, switch theme, lock the app, start/stop macro recording and more.
- **Ctrl+Alt+T**: a terminal on this PC.
- When a connection drops, DariTerm reconnects after 2, 4, 8, 16 and 30 seconds if Settings > Connection "Reconnect when disconnected" is on. After it stops, press Enter in the pane to reconnect. The reason for the disconnect is shown as a line in the terminal.

![Quick connect (Ctrl+K)](connect.png)

## Login and host keys {#auth}

- For a **server you connect to for the first time**, the key fingerprint is shown. If it matches what the server admin gave you, choose [Trust and connect]. If the key changes later you get a warning — do not connect if you do not know why.
- When asked for a password, check **"Encrypt and save, log in automatically next time"** to store it in the vault.
- Key files can be OpenSSH format or PuTTY PPK (v2 and v3). Encrypted keys ask for the passphrase.
- In Edit server > Sign-in, the file you pick with [Choose key file] is shown next to the button as **"Saved key file: id_ed25519"**, so you can see which key you chose when you open it again. For servers saved before this, DariTerm looks in your `.ssh` folder for the file with the same key, shows its name and remembers it when you save (while the vault is unlocked). With "Use saved account", picking a key account shows the name recorded on other servers that use it. If the name is unknown, follow the hint below it and pick the same file once under "Save for this server only". The key itself is stored encrypted in the vault, not read from the file, so moving or deleting the file does not affect connecting.
- If a server that uses an SSH key account or a shared account asks for a password, the shared account is not changed. For a key account the password is not saved — add the key by **right-clicking the title bar** at the top of the SSH pane > **Add public key to this server…**. For a shared password account, a separate account is created for that server.
- **When key sign-in does not work**, the password dialog shows why at the top. "The server did not accept this key" also shows the key type and fingerprint (e.g. `RSA 4096 SHA256:…`), and **once you sign in with the password, the exact cause is looked up on the server and shown at the top of the terminal as one line, "Key sign-in failed because … Fix: …"**:
  - **The public key is not registered** (most common) → right-click the title bar > **Add public key to this server…**
  - **The server does not accept that key type** — e.g. servers with a security policy (FIPS) do not accept ED25519, and accept RSA only from 3072 bits. The accepted key types are listed, so use **Create SSH key** in the same dialog to create a key of that type (e.g. RSA 4096) and register it.
  - For **permissions, owner or SELinux label** problems, the command to run on the server (`chmod go-w …`, `restorecon -Rv ~/.ssh`, …) is shown.
  - If no cause is found, you are asked to have the server administrator check the sshd log. Only server files a normal user can read are checked.
- Other reasons in the password dialog: "This server does not accept key sign-in", "There is no key to use", "The private key could not be read", and for servers that need both, "The SSH key was accepted".
::: win
- **SSH agent**: logs in with the keys loaded in the Windows OpenSSH agent or PuTTY's Pageant.
:::
::: mac
- **SSH agent**: logs in with the keys loaded in the macOS ssh-agent (`SSH_AUTH_SOCK`). Load a key in Terminal with `ssh-add --apple-use-keychain ~/.ssh/id_ed25519`.
:::
- While the app is locked, no password or host-key windows are shown. If a reconnect needs something it does not have, it waits until you unlock and then continues.

## Vault and app lock {#vault}

Server passwords, keys, and jump-server and proxy accounts are stored in the **vault**, encrypted with the app lock password.

![Settings > Security — auto-lock and saved accounts](vault.png)

::: win
- **Auto-lock**: Settings > Security > Auto-lock (minutes). The app locks after that much idle time, when **Windows is locked**, or on sleep. Connections stay open. 0 turns it off.
- Windows lock is detected from **the Windows session's lock state**. A screensaver alone (with "On resume, display logon screen" turned off) does not lock the app, because Windows itself is not locked. The idle-time rule still applies.
- **Unlock with Windows sign-in**: turn it on in Settings > Security to unlock with your Windows account instead of the password.
:::
::: mac
- **Auto-lock**: Settings > Security > Auto-lock (minutes). The app locks after that much idle time or when **the Mac screen is locked** (⌃⌘Q). Connections stay open. 0 turns it off.
- Screen lock is detected from **the Mac's screen lock state**. A screensaver alone (with the password requirement turned off in System Settings > Lock Screen) does not lock the app. The idle-time rule still applies.
- **Unlock with macOS Keychain**: turn it on in Settings > Security to unlock with your login keychain instead of the password. The first time, and after you replace the app with a new download, Keychain asks for access — click [Always Allow].
:::
- **Saved accounts**: rename or delete them in Settings > Security; you can see which servers use each one. Create password items for login scripts here too.
- **Forgot the password**: lock screen > "Reset with recovery code".

## Using the terminal {#terminal}

| To do this | Do this |
|---|---|
| Copy | Drag to select — it is copied right away (or Ctrl+Shift+C) |
| Paste | Ctrl+V or right-click |
::: win
| Send a screenshot to the server | Capture the screen, then Ctrl+V (or Ctrl+Alt+V) → it is uploaded and its path is typed |
| Insert a file path | Drag a file from Explorer onto the terminal |
:::
::: mac
| Send a screenshot to the server | Capture to the clipboard (⌃⇧⌘4), then ⌘V (or ⌥⌘V) → it is uploaded and its path is typed |
| Insert a file path | Drag a file from Finder onto the terminal |
:::
| Find text | Ctrl+Shift+F — matches are highlighted and marked on the scrollbar |
| Font size | Ctrl+= larger, Ctrl+- smaller, Ctrl+0 reset |
| New line without running | Shift+Enter |

> Production protection: on a server whose environment is "Production", typing or pasting commands such as `rm -rf`, `reboot` or `DROP TABLE` asks again instead of running right away. Change the patterns in Settings > Input.

## Tabs, panes and broadcast input {#tabs}

| To do this | Do this |
|---|---|
| Open the same server again beside it | Ctrl+Shift+D (right), Ctrl+Shift+E (below) |
| Move between panes | Alt+arrow keys |
| Maximize one pane | Ctrl+Shift+Enter |
| Switch tabs | Ctrl+Tab, Ctrl+1–9 |
| Reach tabs that do not fit | Mouse wheel over the tabs, the ‹ › buttons to the right of the tabs, or pick from ˅ (tab list) |
| Type into several servers | Ctrl+Shift+B — input goes to every pane in the tab (broadcast) |
| Split the window left/right | Right-click a tab > Send to right side, or drag a tab to the right edge |
| Close a tab | Ctrl+Shift+W |

- In a tab with broadcast on, **commands and macros also run** in every connected pane of that tab.
- The chain icon at the top left types into the panes of **all visible tabs**.
- With Settings > Connection "Restore last layout" on, the next launch reconnects with the same tabs and panes.
- **When there are more tabs than fit in the tab bar**, **‹ › ˅** appear to the right of the tabs (before the + button). ‹ › scroll toward the hidden tabs, and ˅ lists every tab of that view (the current one has a ✓) — pick one to go to it. The mouse wheel over the tabs scrolls them too. Moving to a hidden tab with Ctrl+Tab and the like makes the tab bar follow it, and holding a dragged tab at either end of the visible tabs (on the right, just before ‹) scrolls that way so you can drop it on a hidden position.

### Server OS

The title bar at the top of a pane shows the server OS briefly, such as `Rocky 9.8`, next to `user@address:port`. Until it has been read it shows `unknown`.

- Click `unknown` (or the OS name) and choose **[Read]** in the confirmation: a command that reads the OS is **typed into the shell of this pane**, and its output appears in the terminal. No extra connection is opened, so it also works on servers that allow only one session.
- For SSH it is read **automatically in the background** once when the pane opens — it uses a channel separate from the terminal, so nothing is typed into the pane. If it differs from the saved OS (for example after a reinstall), the pane shows a line such as `● Server OS changed: CentOS 7 → Rocky 9.8`. If the server does not allow another channel (MaxSessions 1, etc.) the value stays as it was (`unknown` or the saved one); use the button then. Telnet and serial are read only with the button.
- The OS is saved to the server entry and shown from the start of the next connection. Click again to read it anew.
- Click only at a shell prompt — if a program such as vim is open, the text goes to that program. Devices without a shell end with "Could not read" after 5 seconds.
- Hover to see the long name (for example `Rocky Linux 9.8 (Blue Onyx)`), the kernel and when it was read. Local terminals do not have it.

## Jump servers {#jump}

A jump server (bastion, ProxyJump) is an SSH server you go through to reach servers that are not reachable directly.

- Server editor > Advanced > **Jump server**: choose a saved SSH server or "Enter manually" and type `user@host:port`.
- A jump server can have its own jump server, so chains of several hops work (up to 5).
- Authentication to the target happens from this PC. Your keys and passwords are not placed on the jump server.
- The password of a manually entered jump server is saved as a separate vault item named `{display name} jump server`.
- SSH agent forwarding applies to the target server only.

## Proxies and proxy commands {#proxy}

Choose in Server editor > Advanced > **Connect through a proxy**. With a jump server, only the proxy of the outermost server (the one this PC connects to) is used.

![Server editor > Advanced — proxy command](proxy.png)

- **HTTP proxy (CONNECT)** and **SOCKS5 proxy**: address and port, plus a user name and password if needed (saved in the vault as `{display name} proxy`).
- **Proxy command (ProxyCommand)**: the path to the server is the input/output of an external command, just like OpenSSH's ProxyCommand.
  - `%h` becomes the server address, `%p` the port, `%r` the user name, `%%` a literal `%`.
  - Examples: `ssh -W %h:%p bastion`, `ncat --proxy proxy:8080 %h %p`, `cloudflared access ssh --hostname %h`
::: win
  - On Windows it runs as if typed in Command Prompt (cmd). The program must be installed on this PC.
:::
::: mac
  - On a Mac it runs through `/bin/sh -c`. The program must be installed on this Mac.
:::
  - If the command does not respond within 20 seconds it is stopped; if it exits right away, the end of its error output is added to the connection error.
  - Status lines show only the program name (its arguments may contain secrets).

## Port forwarding {#forward}

Add forwards in Server editor > **Port forwarding**.

![Server editor > Port forwarding tab](forward.png)

| Type | Meaning |
|---|---|
| L (local) | Connections to a port on this PC go to an address on the server side |
| R (remote) | Connections to a port on the server go to an address on this PC's side |
| D (dynamic) | A port on this PC becomes a SOCKS proxy (point your browser at it to reach the server's network) |

- An **AI tool running on the server** needs one R forward to use DariTerm's AI connection (MCP). Do not enter that one by hand — turn it on in Server editor > **AI connection** tab (see [AI connection (MCP)](#mcp)). It then appears in this table as the "AI connection on this PC" row, where only the port on the server can be changed.

- After connecting, the terminal shows one line per forward with its result.
- Click the **`⇄ N`** button in the pane header (or right-click the pane > View port forwarding) to see the list: type, listen address, destination, state (active / failed with the reason), **connections open now** and **traffic** (↑ bytes sent · ↓ bytes received since connecting).
- The numbers are read when the window opens. Click [Refresh] to update. [Copy] copies the list as text.
- Traffic is counted from the side of the program using the forward: ↑ is what it sent, ↓ what it received. Dynamic (D) forwards also count the few bytes of SOCKS negotiation.

## Agent forwarding {#agent}

::: win
Turn on Server editor > Advanced > **SSH agent forwarding** to use the keys in this PC's agent (Windows OpenSSH agent or Pageant) inside the server — for example to `ssh` further or `git clone` without copying keys to the server.
:::
::: mac
Turn on Server editor > Advanced > **SSH agent forwarding** to use the keys in this Mac's ssh-agent (`SSH_AUTH_SOCK`) inside the server — for example to `ssh` further or `git clone` without copying keys to the server.
:::

> Only turn it on for servers you trust. While connected, that server's administrator can ask your agent to sign.

## Create an SSH key and add it to a server {#ssh-keys}

How to switch a server from password to key sign-in.

1. **Settings > Security > Saved accounts** > [Create SSH key]: enter a name, the type (Ed25519 recommended, RSA 4096 for older servers) and an optional passphrase, then [Create]. The key is stored encrypted in the vault.
2. In an SSH pane signed in to the server with a password, **right-click the title bar** at the top of the pane > **Add public key to this server…**, pick the key and click [Add]. One line is added to `~/.ssh/authorized_keys` on the server (nothing changes if it is already there).
3. Leave "Sign in to this server with this key from next time" on to switch the server settings to key sign-in as well.

- [Public key] on a key account shows the public key line and fingerprint to copy (for other servers, GitHub and so on).
- Adding runs `sh` on the server. If the server has no `sh` (for example Windows OpenSSH), copy the public key and add it yourself.

## Keep session (tmux) {#tmux}

With Server editor > Advanced > **Keep session (tmux)** on, connecting attaches to a tmux session. Work on the server keeps running when you close the app or lose the connection, and reopening returns to the same screen.

- tmux must be installed on the server. An empty session name uses the display name.
- To end it completely, type `exit` in that pane.
::: win
- Local terminals can use it in a WSL shell.
:::
::: mac
- Local terminals can use it too when tmux is installed on this Mac (Homebrew etc.).
:::

## Telnet, serial and local terminals {#serial}

- **Telnet**: address and port (default 23). The reason for a disconnect (closed by the server / network error) is shown in the terminal.
::: win
- **Serial**: port (COM), speed, data bits, parity, stop bits, flow control (none, XON/XOFF, RTS/CTS), what Enter sends (CR, LF, CRLF), local echo. Unplugging the device shows "Port closed (reason)"; serial does not reconnect automatically.
- **Local**: a shell on this PC (cmd, PowerShell, WSL…) and a start folder.
:::
::: mac
- **Serial**: port (pick the device starting with `cu.`, such as `/dev/cu.usbserial-…`), speed, data bits, parity, stop bits, flow control (none, XON/XOFF, RTS/CTS), what Enter sends (CR, LF, CRLF), local echo. Unplugging the device shows "Port closed (reason)"; serial does not reconnect automatically.
- **Local**: a shell on this Mac (zsh, bash…, started as a login shell with the same PATH as Terminal) and a start folder.
:::
- **Encoding** (SSH, Telnet, serial): UTF-8, EUC-KR, CP949, Shift_JIS, EUC-JP, GBK, Big5, Latin-1.

## Serial hex view, hex send and XMODEM {#serial-tools}

In the right-click menu of a serial pane (while connected).

- **Show as hex**: received bytes are shown as hex and text, like `01 41 FF  |.A.|` (16 bytes per line, each received chunk on a new line). Click again for "Show as text".
- **Send hex…**: sends bytes written like `01 03 00 00 00 0A C5 CD` as they are (spaced, run together or `0x01,0x03`). The window stays open so you can send the same value again.
- **Send with XMODEM / XMODEM-1K**: pick a file, then start receiving on the device (for example `loadx` in a boot loader). 1K uses 1024-byte blocks and is faster (only when the device uses CRC).
- **Receive with XMODEM**: pick a name to save as, then start sending on the device. The padding (0x1A) at the end of the last block is removed.
- During a transfer, keys are not sent to the device. Press **[[Ctrl+C]]** or "Cancel XMODEM transfer" to stop.

## File transfer (SFTP) {#sftp}

1. Connect with SSH, then press **Ctrl+Shift+S** (or the top-right icon).
2. The server's files appear on the right. The list opens in **the folder the terminal is in** (wherever you `cd`'d to) — local terminals too; when that cannot be read, it opens the folder you last viewed (or home).
::: win
   - Upload: drag files from Explorer onto the list
:::
::: mac
   - Upload: drag files from Finder onto the list
:::
   - Download: right-click a file > Download
   - Edit: right-click a file > **Edit** (inside DariTerm — see "Editing files" below) / "Edit with an app on this PC" (opens another program; saving uploads it back)
   - Compare: right-click a file or folder > **Select for compare**, then right-click in another file list > Compare (see "Comparing files and folders" below)
   - Preview: double-click a file
   - Sort: click the Name, Size or Modified header (folders stay on top)
   - [Move terminal to this folder]: `cd` to the folder you are viewing
3. **Server-to-server copy**: drag files from one server tab to another; progress appears in the copy list at the bottom.
   - **Dropping on a terminal (or a tab) copies into the folder that terminal is in** — wherever you `cd`'d to (inside tmux, the folder of the tmux pane you are looking at). This works on Linux servers and in local terminals on Windows (PowerShell, Command Prompt); when the folder cannot be read, files go to the folder you last viewed in that terminal's file list (or home).
   - Dropping on a folder in the file list copies into that folder; dropping on empty space copies into the folder the list shows.
4. While transferring, files are written under a temporary name `name.dtpart-xxxxxxxx` and renamed when done, so an interrupted transfer leaves the original file intact.
5. **[Cancel]** in the transfer list stops an upload or download. The temporary file is deleted and the remaining files started with it are not sent.

### Resuming a transfer
If the connection drops during a transfer, the temporary file (`.dtpart-`) is kept. **Send the same file to the same place again** and a dialog asks what to do.

- **[Resume]**: continues from where it stopped. The end of the partial file is first compared with the source; if it differs, the transfer starts over.
- **[Delete and start over]**: deletes the partial file and sends everything again.
- A resumed file is checked against the source (checksum) when it finishes. If it differs, the transfer fails and the received file is deleted.
- If the server cannot calculate a checksum (SFTP-only accounts and the like), you are asked whether to verify. Verifying reads the whole file again, so it takes time.
- If the partial file is 1 MB or smaller, or the source has changed, the transfer starts over without asking. Server-to-server copies are not resumed.

## Editing files (built-in editor) {#editor}

Open a text file on a server or on this PC (config files, scripts, logs) inside DariTerm, change it and save it. No need to download it or start `vi` in the terminal.

::: win
![Editor window — tabs, find and replace, syntax colors, status bar](editor.png)
:::

- **Opening**: right-click a file in the file list > **Edit**, or [Edit] in the preview window. The **editor window** opens separately, with one tab per file. A file that is already open just gets its tab selected.
- **Which files**: text files up to 10 MB. Larger files and non-text (binary) files are not opened.
- **Save**: [[Ctrl+S]] or [Save]. A tab with unsaved changes shows a dot next to its name.
  - The file is written to a temporary name in the same folder (`name.dtpart-xxxxxxxx`) and renamed when complete. If the connection drops while saving, the original file is untouched; file permissions are kept.
  - If the file was **changed somewhere else after you opened it**, DariTerm asks before overwriting — [Overwrite] · [Reload] (your changes are lost) · [Cancel]. Whether it changed is judged by the file's contents.
  - If a file was opened with garbled characters (the bar at the top is showing) and you save it as it is, DariTerm asks first — saving loses the original contents at the garbled places for good. Reopen it with the right encoding, then save.
  - Files on a **production (prod) server** ask for confirmation the first time you save in each tab.
- **Save as**: [[Ctrl+Shift+S]] or [Save as].
  - **Another path on the same server**: type the path. If that file exists you are asked whether to overwrite it. After saving, the tab points to the new file.
  - **A copy on this PC**: writes the current text to the place you pick in the save dialog. The tab keeps pointing to the server file.
- **Find and replace**: [[Ctrl+F]] · [[Ctrl+H]] — match case, regular expression, whole word, [replace all]. Enter goes to the next match, Shift+Enter to the previous one. [[Ctrl+G]] jumps to a line number.
- **Garbled text — change the encoding**: the encoding is detected when a file is opened. If the guess is wrong, click the encoding in the status bar (for example `UTF-8`) and pick one under **Reopen with encoding**: UTF-8 · UTF-8 BOM · UTF-16 LE/BE · CP949 (EUC-KR) · Shift_JIS · EUC-JP · GBK · Big5 · Latin-1. A banner at the top tells you when some characters could not be read. The file itself is not changed.
  - **To convert the file to another encoding**, pick it under **Save with encoding** in the same menu and save. If the text contains a character that encoding cannot represent, nothing is saved and you are told which character on which line (it is never replaced with a question mark).
- **Line endings**: `LF` / `CRLF` in the status bar. They are kept as read; click to change. If a file mixes both, the more common one is used and a bar at the top tells you — saving makes them all the same.
- **Syntax colors**: the language is taken from the file name (or a `#!` first line) — shell scripts, PowerShell, Python, Perl, Ruby, Lua, HTML, CSS, JavaScript, TypeScript, JSON, XML, YAML, TOML, INI/conf, Nginx, Dockerfile, SQL, Markdown, Go, Rust, C/C++, Java, Diff. Click the language name in the status bar to change it.
- Closing a tab with unsaved changes asks whether to save; closing the editor window or the app also asks while files are unsaved.
- If the server connection drops, the tabs and your changes stay. Save after it reconnects, or rescue the text with Save as > **A copy on this PC**.
- The editor window moves independently of the main window (it does not snap to it). While the app is locked, its contents and file names are hidden and nothing is saved until you unlock.
- To edit with another program instead, right-click > "Edit with an app on this PC" still works.

## Comparing files and folders {#compare}

See whether two files (or two folders) in different places are the same, and where they differ. Server and server, server and this PC, or two folders on the same server all work. Server files are not downloaded — only as much as needed is read.

1. In one file list, right-click a file (or folder) > **Select for compare**. The row is highlighted, and every open file list shows a `Compare: name (server)` line at the bottom (✕ clears it).
2. In another file list (another tab, another server, this PC), right-click the other one > **Compare with 'name'...**. Files compare with files, folders with folders.
3. Choose **text** or **binary** and the **compare window** opens. The left side is the one you selected first. The selection stays, so you can go on comparing the same item with others.

### text — differences side by side

::: win
![Compare window, text — changed lines and the characters changed inside them](compare.png)
:::

- Lines are aligned and shown side by side; inside a changed line the changed characters are marked more strongly. Long runs of equal lines are folded (click to unfold).
- At the top: the **number of differences** and ▲ ▼ (previous / next difference). **Ignore whitespace differences** treats lines that differ only in spaces and tabs as equal and does not mark them. Lines that differ only in line endings (LF vs CRLF) are not counted; a note tells you.
- If text looks garbled, click the encoding in that side's header to change it (each side separately).
- Nothing is edited in the compare window. The pencil icon in a side's header opens that file in the editor window.
- **Files over 10 MB and non-text files are not compared as text** (they are never cut short and compared). You get a note and a [Compare as binary] button.

### binary — size · first 5 KB · last 5 KB · checksum

::: win
![Compare window, binary — table and hex view](compare-binary.png)
:::

- Compares **size → first 5 KB → last 5 KB → checksum (SHA-256)** in that order and tells you whether the two files are the same. Works for files of any size.
- If an earlier step already differs, the checksum is not computed (it takes time on large files). Press [Calculate] in the table if you need the values. Click a value to copy it.
- A server file's checksum is computed on the server (`sha256sum`, or `shasum`). If the server cannot do it, the file is read and the checksum computed on this PC, which is slow for large files — progress is shown and you can [Cancel].
- The **hex view** below shows the differing bytes in the first and last 5 KB.

### Folders

::: win
![Compare window — folder comparison list](compare-folder.png)
:::

- Both folders are walked including subfolders, entries are paired by name and shown as **different · left only · right only · same**. **Show differences only** is on by default.
- File pairs are judged with the mode you chose — text reads and compares the contents (pairs over 10 MB are judged as binary), binary uses size, the first and last 5 KB, and the checksum.
- **Double-click** a file row to open that file's comparison; [Back to folders] returns to the list.
- Up to 5,000 entries per side and 20 levels deep are walked. Beyond that, only what was walked is compared and you are told. Links are not followed.
- Files and folders that cannot be read (no permission) are marked **Could not read** and the rest is still compared. While anything is unread, the folders are not reported as the same.

## ZMODEM (sz · rz) {#zmodem}

Transfer files where SFTP is not available (shells reached through several jump servers, accounts switched with `sudo`/`su`, serial devices).

- Run `sz file` on the server → it is received on this PC (the folder in Settings > File transfer, or Downloads if empty).
- Run `rz` on the server → choose files on this PC to send.
- Press [[Ctrl+C]] to cancel. The transfer stops if the server does not respond for 60 seconds.
- The server needs a program such as `lrzsz`. It usually does not work inside tmux.

## Commands and variables {#snippets}

Save commands you use often and type them with one click.

1. Open Macros & snippets with the `<>` icon at the top left and click **[New command]**.
2. Name, command (multiple lines allowed), and "Type and run" (adds Enter).
3. Click an item to type it into the current pane. In a tab with broadcast on, it goes to every pane in the tab.

### Variables
Put `{{name}}` in a command to be asked for the value when you run it. Give a default with `{{name:value}}`.

```
systemctl restart {{service}} --no-block {{options:-q}}
```

Names starting with a dot, such as `{{.Names}}`, are not variables (Docker format stays as is). To type the braces literally, write `\{{name}}`. Last values are remembered while the app is running.

> Commands and macros are stored unencrypted. Do not put passwords in them.

## Macros {#macros}

A macro is a list of steps. It waits for the result of one input before sending the next. Macros have a blue **"Macro · N steps"** badge in the list.

![Macros & snippets — the blue badge marks a macro](macros.png)

- **Create**: [New macro]. Each step has *wait for* text (empty = wait until output is quiet for 0.5 s, at most 10 s), *send* text and whether to press Enter. If the wait-for text does not appear within 30 seconds, the macro stops.
- **Record**: click [Record macro] (the circle), type in the terminal as usual, then click again to stop. Each Enter becomes a step. A red badge shows in the status bar while recording.
- **Run**: click it in the list to run it in the current pane. **In a tab with broadcast on, it runs separately in every connected pane of the tab** (each pane waits for its own output). Panes already running a macro are skipped.
- **Stop**: the item's [Stop] while it runs.
- If any target pane is a production server and the macro contains a dangerous command, you are asked first.
- Write control characters as `\x03` ([[Ctrl+C]]) or `\e` (Esc). Variables `{{name}}` work too.

### Shortcuts
Settings > Shortcuts has three macro commands. They have no key at first (to avoid clashing with vi and tmux) — assign your own.

| Command | What it does |
|---|---|
| Start/stop macro recording | Records the current pane's input, or stops |
| Run last macro again | Runs the last macro again with the same variable values in the current target (every pane of the tab with broadcast on) |
| Stop macro in this pane | Stops the macros running in the current target |

## Login script {#login-script}

Automates what you type right after connecting (`sudo su -`, `enable` on network devices…). Server editor > **Automation** tab.

![Server editor > Automation — login script and this server's output triggers](login-script.png)

- Each step has *wait for* and *send* text. When the wait-for text appears in the output, the send text plus Enter is sent and the script moves on. An empty wait-for sends immediately. Case is ignored.
- It runs once from the top on every connection (including reconnects). It stops if a step does not advance within 20 seconds or when you type yourself.
- `{{password}}` becomes the password you logged in to that server with (SSH password login).
- **Vault value**: for a password **different** from the login password (su, enable…), do not write it in the send text — choose a vault item in [Vault value]. That item's password is sent and only the item id is stored in the file.
  - Create items in Settings > Security > Saved accounts, or by saving a password in a server editor.
  - While the app is locked, a value already read once for that connection can be reused. If it was never read, nothing is sent and the script stops.
- When the script finishes, the Advanced tab's "command after connecting" (or the tmux attach) is sent.

> Send text is stored unencrypted. For passwords use `{{password}}` or a vault value.

## Keyword highlighting {#highlight}

Settings > **Output rules** > Keyword highlighting. Colors words in terminal output (for example `ERROR` red, `WARN` yellow).

- Text or regular expression, case sensitivity, text color or background.
- Earlier rules win. Only the display changes; logs and copied text are unchanged.

## Output triggers {#triggers}

When certain text appears in the output, notify, beep or reply automatically. Output of tabs you are not looking at is watched too.

::: win
![Settings > Output rules — output triggers and Windows notifications](triggers.png)
:::
::: mac
![Settings > Output rules — output triggers and macOS notifications](triggers.png)
:::

- **Rules for every connection**: Settings > Output rules > Output triggers.
- **Rules for one server**: Server editor > Automation > "Output triggers for this server". They apply only in panes connected to that server, together with the rules in Settings, and are saved with the server.
- Per rule: text (regex allowed), case, **notify**, **sound**, **auto reply** (text to send, Enter).
::: win
- **Windows notifications**: with "Also show a Windows notification when the app is in the background" on (default), a matching rule with notify on also shows a Windows notification when the DariTerm window is not in front. Several lines matched at once become one notification.
:::
::: mac
- **macOS notifications**: with "Also show a macOS notification when the app is in the background" on (default), a matching rule with notify on also shows a notification in the macOS Notification Center when the DariTerm window is not in front (macOS asks for permission once). Several lines matched at once become one notification.
:::
- The same rule fires at most once a second per pane. If its auto reply fires more than 5 times in 10 seconds, the rule is turned off for that pane (to stop endless loops).
- Auto replies are not sent to production servers (when the production command warning is on). Echo of the line you are typing and text inside full-screen programs (vi…) are ignored.

## Output log {#log}

Turn it on in Settings > **Logs**.

![Settings > Log](log.png)

- Saves terminal output per connection as a text file (`{display name}-{date-time}.log`). [Open log folder] opens the location.
- Timestamp each line, keep ANSI as received (with colors), flush interval, retention (old files are deleted automatically).
- Connections already open start logging from that moment.

## Server monitor {#monitor}

Watch **CPU and memory usage** of servers connected over SSH (Linux, macOS, FreeBSD, Windows) as line charts in a separate window — up to 6 servers at once.

- Click the **monitor icon** on an SSH pane header (next to the server OS, a heartbeat shape) to put that server in the first free slot of the monitor window and open it. If all 6 slots are in use you only get a notice — close another server with ✕ in the monitor window and try again.
- The same icon in the top-left icon row opens and closes the monitor window. Closing it stops all monitors (you are asked first if any are running).
- Values are read every Settings > Connection > **Server monitor interval** (1–60 seconds, default 5) and only the **last hour** is kept. CPU is usage across all cores; memory is real usage excluding cache (0–100%).
- Each slot draws CPU (blue) and memory (green) in one chart, and the current values on the slot header use the same colors. Hover over a chart to see the time and percentages. The **Excel icon** on a slot header saves the last hour to an `.xlsx` file.
- **Disk usage**: the slot header shows only the fullest disk, like `/var 93%` (read about once a minute) — orange at 80% or more, red at 90% or more. Hover over it to see usage and free space for every disk.
- **Magnetic docking**: drag the monitor window close to an edge of the main window and release to dock it there. Docked left or right, servers stack vertically one per row; docked at the top or bottom, they line up horizontally. A docked window follows the main window as it moves or resizes. Drag it away to undock and return to the 6-slot grid.
- Nothing is typed into the terminal while reading — it uses a separate channel on the connection, so servers that allow only one channel (MaxSessions 1) cannot be monitored. The server OS is detected automatically and read with commands for that OS — Linux, macOS, FreeBSD and Windows (OpenSSH server) only.
- Closing a monitored pane asks first and stops its monitor. Closing the DariTerm main window also closes the monitor window.

## Merged log {#merged-log}

See the output of several session windows **merged into one window in time order**. Use it when you `tail -F` logs on several servers and want to see what another server did right before an error. Up to 4 windows.

- Click the **merged log icon** (a scroll) in a session window header to add that window's output and open the merged log window. Click it again to remove it at once. When 4 are in, you only get a notice.
- Works for SSH, Telnet, serial and local terminals. DariTerm sends nothing to the server — it **copies what the terminal shows**, so any command you run in the terminal works: `sudo tail -F …`, `journalctl -f`, `docker logs -f`, `kubectl logs -f`. Keep using and typing in the terminal as usual. Command lines you type yourself (prompt, `^C`) do not show up in the merged log — only their output does.
- The same icon in the top-left icon row opens and closes the merged log window. Closing it removes everything without asking, and the received lines are gone.
- Lines are merged one by one as they arrive from the servers. If they come in bursts, the server is sending them in bursts — for example, where `tail -F` checks the file once a second, use `tail -F -s 0.1 <file>` to check more often.
- Each line shows the **time it arrived** (this PC, milliseconds) and the **window name** (session color). Two windows on the same server get `web-01 (2)`. Colors (ANSI) are removed; your keyword highlight rules still apply.
- **Session list** at the top: one pill per window.
  - Click a name to **highlight only that window's lines** and dim the rest. Click again to clear.
  - Right-click > [Hide] / [Show only this session] filters the view only (lines keep coming). When something is hidden, [Show all] in the notice bar restores it.
  - ✕ removes the window at once. Lines already received stay, with a `— name removed —` mark.
- **Tool row**: filter (case-insensitive, `.*` for regular expressions, [Exclude] drops matching lines) · [Pause] (freezes the view only) · [Clear] · [Save] (the lines now shown, to a file) · [Keep writing to a file] (every line from now on is appended to the file you pick).
- Scrolling up stops following and shows a `n new lines ↓` button. **Double-click** a line to jump to its session window.
- Disconnects and reconnects add a mark line. While a full-screen program such as vim or less runs, its screen is skipped and one mark line is left.
- Only the latest **200,000 lines** are kept in memory (Settings > Connection > **Merged log lines kept**, 50,000–1,000,000); older lines go first. If output is so heavy that the window falls behind, a `— n lines skipped —` mark appears (the terminals do not slow down).
- The merged log window **snaps to the main window edges** like the monitor window, but not to the side the monitor window already uses. When the app locks, the lines are hidden.

## AI connection (MCP) {#mcp}

Lets AI tools such as the claude CLI **read the output of DariTerm session panes directly**. Instead of copying terminal output and pasting it, you just ask "look at the error in the web-01 pane". By default the AI tool can **only read** — it cannot send commands to servers and never receives vault contents such as passwords or keys. If you allow it separately, it can also run commands and transfer files (see "Letting AI control sessions" below). It is off by default.

::: win
![Settings > AI connection](mcp.png)
:::

### Turning it on and registering

1. In Settings > **AI connection**, turn on **Enable AI connection**. When you see "Listening on 127.0.0.1:47821" it is ready.
2. Under **Command to register with an AI tool**, pick the tool you use (**Claude · Gemini · Codex**) and register.
   - **Claude · Gemini**: click [Copy command], paste it into a terminal (a local terminal tab in DariTerm works too) and run it **once**. The command starts with `claude mcp add …` (`gemini mcp add …` for Gemini) and registers DariTerm with that CLI.
   - **Codex**: the codex CLI cannot take the token on the command line. Click [Copy settings] and paste the text at the end of the `.codex/config.toml` file in your home folder (three lines starting with `[mcp_servers.dariterm]`).
3. **Right-click the title bar** of the session pane you want the AI to see and turn on **Show to AI**. An `AI` mark appears in the pane header; click the mark to turn it off.
4. Open the AI tool you registered (the claude, gemini or codex CLI) again and ask. For example: "Find the recent errors in the web-01 session in DariTerm".

### Using it from an AI tool on a server you connect to with DariTerm

If you run an AI tool such as the claude CLI on a server you reached over SSH with DariTerm, the tool runs on the server and cannot reach DariTerm on this PC directly (DariTerm listens only on `127.0.0.1` inside this PC). It needs an **SSH remote forward (RemoteForward)** from a port on the server back to this PC, and the **AI connection** tab of the server editor turns that on in one step.

1. Right-click the server in the server list > Edit > open the **AI connection** tab (SSH servers only).
2. Turn on **Let AI tools on this server reach DariTerm**. Normally leave the port on the server as it is — change it only when that port is already in use on the server.
3. Under **Registration command to run on the server**, pick your tool and click [Copy command] (it appears only while the AI connection on this PC is on — if it is off, turn it on in Settings > AI connection first).
4. Reconnect with [Save and connect]. When the port forwarding notice in the terminal shows `R  127.0.0.1:47821  →  127.0.0.1:47821` without a failure mark, it is working.
5. Paste the copied command into a terminal on that server and run it **once** (for Codex, paste it into `~/.codex/config.toml` on the server).
6. Right-click the session's **title bar > Show to AI**, then start the AI tool on the server again and ask.

- You do not need to enter anything on the Port forwarding tab. If you add the forward there with type L by mistake, it collides with the AI connection port on this PC and fails with `bind: Only one usage of each socket address…` — turning it on in the AI connection tab also converts such a row to the right values.
- The PC side always leads to the AI connection that is on right now — if you turn the AI connection on or change its port after connecting, you do not need to reconnect. If you connect while the AI connection is off, the terminal shows one line saying "The AI connection on this PC is off", and while it is off, connections coming in from the server are not passed on to anything.
- If you leave the port on the server empty, it is set to the AI connection port of this PC at the time you connect. If you change the AI connection port later, the port on the server changes from the next connection on, so run the registration command on the server again (if you enter the port on the server as a number, it does not change).
- After you turn it on and save in the server editor, [Reconnect] on a window that was already open also applies it.
- If the forward is reported as failed: the server's `sshd_config` blocks it with `AllowTcpForwarding`, or that port is already in use on the server (for example another person or another PC opened a tunnel to the same server — change the port on the server).
- **If you open several windows (tabs) to the same server**, this forward is reported as failed from the second window on — the first window already holds that port on the server, and it keeps working as long as the first window stays connected. If you close the first window, reconnect one of the remaining ones. After a network drop and automatic reconnect it can also be reported as failed while the earlier dropped connection is still alive on the server — click [Reconnect] a little later.
- Other users of that server can reach this port too. A token is required to connect, but the token stays in the AI tool's settings file on the server, so take care on shared servers.
- **On a shared server, take a failed forward seriously**: if another user's program holds that port, the AI tool on the server sends the token to that program. If the terminal shows the line "The forward for the AI connection could not be set up" and you have no earlier window open to the same server, change the port on the server, create a new token in Settings > AI connection, and run the registration command again.
- If the server's `sshd_config` has `GatewayPorts yes`, this port is also open to the network outside the server (DariTerm asks for `127.0.0.1` only, but the server ignores that). On such a server it is safer not to turn this on.

### Using it from an AI tool on a server you reach with another SSH program (reverse tunnel)

If you connect to a Linux server with VS Code Remote-SSH and use an AI tool such as the claude CLI on that server, the tool runs on the server and cannot reach DariTerm on this PC directly. Add a **reverse tunnel** to the SSH connection you already use, and the server's `127.0.0.1:47821` leads to DariTerm on this PC. It works the same on Windows and Mac.

1. In Settings > AI connection, under **Use from an AI tool on a server you reach over SSH**, click [Copy line]. It is one line such as `RemoteForward 47821 127.0.0.1:47821` (if you changed the port, it shows that port).
2. Open this PC's SSH config file and paste the line under that server's `Host` entry. On Windows the file is `C:\Users\<user>\.ssh\config`, on Mac `~/.ssh/config` (see the example below).
3. In VS Code, **disconnect and connect again**. To try it once from a terminal, use `ssh -R 47821:127.0.0.1:47821 me@192.168.0.10`.
4. Run the registration command in a **terminal on the server** (the remote terminal in VS Code). Keep the address as `http://127.0.0.1:47821/mcp`. For Codex, paste the text into `.codex/config.toml` on the server.
5. On the server, run `curl -s -o /dev/null -w "%{http_code}\n" http://127.0.0.1:47821/mcp`. If it prints `401`, the tunnel reaches DariTerm (401 because the request had no token).

Example SSH config file:

```
Host my-linux
    HostName 192.168.0.10
    User me
    RemoteForward 47821 127.0.0.1:47821
```

- If it prints `000`, **the tunnel is not open**. Check that you connected again **after** editing the config file, and that you connected **by the Host name** such as `ssh my-linux` — if you connect by IP such as `ssh me@192.168.0.10`, that Host entry does not apply. In VS Code, close every remote window and connect again (reloading the window keeps the old connection). DariTerm must be running on this PC with AI connection turned on.
- Use **only `127.0.0.1` or `localhost`** as the address. If you register with the server's IP or name, DariTerm rejects it (403).
- If 47821 is already in use on the server (a shared server), change only the first port — add `RemoteForward 47901 127.0.0.1:47821` and register with `http://127.0.0.1:47901/mcp`.
- If you open several VS Code windows, the second one may warn that forwarding failed, but it keeps working while the first connection's tunnel is alive. Closing the first connection closes the tunnel.
- The tunnel does not open if the server's `sshd_config` disables `AllowTcpForwarding`.
- While the tunnel is open, **other users of that server** can reach the port too. They still need the token, but the token is stored in the AI tool's settings file on the server, so take care on shared servers. Do not widen the tunnel to `0.0.0.0`.
- Even through the tunnel, "this PC" in file upload and download means **the PC running DariTerm**, not the server.

### What the AI tool can read

| Tool | What it returns |
|---|---|
| Session list | Name, target, connection state and server OS of the sessions shown to AI |
| Read output | Recent output of such a session (with line numbers, up to 500 lines per call) |
| Search output | Lines matching a regular expression, with the lines around them |
| Server list | Name, folder, address, port, user and environment of saved servers (passwords, keys, notes and login scripts are left out) |
| Log file location | Path of the log file of a session that has output logging on |
| Read and search the log | Reads the log file of a session that has output logging on, by line range or regular expression. Output older than the 5,000 lines kept in memory is read this way |

### Letting AI control sessions

Besides reading, you can let the AI tool **run commands and transfer files**. Both of the following must be on.

1. In Settings > AI connection, turn on **Let AI control sessions** (off by default).
2. Right-click the **title bar** of the session pane you want to hand over and turn on **Allow AI control**. The mark in the pane header changes to `AI ✎`; click it to turn control off. It also turns off when the session closes or the app restarts ("Show all sessions to AI" does not turn it on).

| What the AI tool can do | Details |
|---|---|
| Run a command | Types one command line into the terminal and presses Enter, waits until it ends or the text you want appears, then reads the output |
| Type on the input line | Puts a command on the input line without Enter. You review it and press Enter yourself |
| Wait for output | Waits until a given text appears or the output goes quiet, e.g. "tell me when the build is done" |
| Files | List a folder, read a file, upload and download between this PC and the server (SFTP over SSH; this PC's files in a local terminal) |
| Open and close sessions | Connects to a server from your server list in a new tab, or closes a session |
| State and metrics | The shell's current folder, whether a program is running, the server's CPU, memory and disk |
| Merged output | Reads the output of several sessions merged in time order |
| Interrupt | Sends Ctrl+C to the session to stop a command that does not end. It also clears text the AI left on the input line |
| Copy files between sessions | Copies files on one session's server to another session's server (they pass through a temporary folder on this PC, which is deleted afterwards) |

**DariTerm asks you first.** The approval window shows the exact command or paths. Check them and click [Allow] or [Deny] (no answer within 2 minutes counts as a denial).

- **Always asked**: opening a session, copying files between sessions, anything in a session whose environment is marked production (prod), and commands that look dangerous (deleting, shutting down, disks, `sudo` and the like).
- **Interrupt (Ctrl+C)**: stopping a command the AI has just run asks only in production sessions. After you ran a command in that pane yourself, or while a screen such as vim or top is up, it always asks.
- **Exit code**: commands the AI runs may show `; echo "[dariterm:exit=…]"` at the end. It lets the AI know whether the command succeeded, and the approval window says "A short echo that reports the exit code is appended to the command."
- Everything else follows the **control level** you picked for the pane (below). The default level, "Ask, then run", asks for every command, typed text, file read, transfer and close. If you tick **Don't ask again for 'ls' commands in this session** in the approval window, the same command (same first word — `ls -la`, `ls /var/log`) is not asked again until that session closes. A different command is asked the first time. Commands containing shell special characters such as `|`, `;`, `$` or `*`, commands in a local terminal, and file reads and transfers, are still asked. Commands containing characters that can disguise a command (quotes, backslash, `$`, `*`, …) are asked at every level.
- Commands typed by the AI appear **in the terminal as usual**. What it did (commands, paths) is written to `mcp-access.log`.
- The AI cannot type while a full-screen program such as vim or top is open, while a program is running, or during a file transfer (ZMODEM).
- The AI's file tools can **neither read nor write** the DariTerm data folder (vault, settings, token), secret folders on this PC such as `.ssh` and `.aws`, the startup folder, shell profiles, or config files such as `.gitconfig` and `.npmrc`. A folder that contains such a place (your home folder, for example) cannot be transferred as a whole either.
- If you left half-typed text on the input line, the AI's command is appended to it. Do not leave half-typed text in a pane you handed over.
- Output from a server may contain sentences meant to trick the AI. Allow a request only when the command in the approval window **matches what you asked for**. Allow production servers only when you really need to.

#### Choosing how much to hand over (control level)

Right-click the title bar of a pane with **Allow AI control** on again to pick one of four levels (`●` marks the current one).

| Level | What the AI does |
|---|---|
| Type on the input line only (I press Enter) | Only places a command on the input line. It runs when you press Enter. Running commands, files and closing are not available |
| Ask, then run (default) | Always asks before running a command, typing, reading a file, transferring or closing (except commands you ticked "Don't ask again" for) |
| Run read-only commands without asking | **Read-only commands** such as `ls`, `tail`, `grep`, `df` and `ps` run without asking (in production sessions too). Other commands and file transfers still ask |
| Ask only for risky actions | Asks only for production (prod) sessions, commands that look dangerous, opening sessions and copying between sessions; **other commands and file transfers run without asking**. A command that writes or deletes files also runs as is when it is not on the danger list, so use this only for servers you can hand over |

- The level a session starts with follows **Default control level per environment** in Settings > AI connection. For example: production (prod) "type on the input line only", development (dev) "run read-only commands without asking".
- "Read-only commands" are only the commands and options on DariTerm's built-in list. A command that contains `>`, `$` or `*`, has an option that is not on the list, or mentions a name such as `.ssh`, `password` or `.env` asks as usual. `systemctl status` and `journalctl` count only with `--no-pager`.
- Read-only commands joined with `|`, `;` or `&&` (`ls; df -h | tail`) are not asked when every joined command is read-only. If any one is not (`ls; rm x`), it asks.
- It works in SSH sessions only (DariTerm must be able to confirm the shell is at its prompt). Local terminals, Telnet and serial sessions ask as usual.

#### Masking secrets

**Mask secrets in output given to AI** in Settings > AI connection (on by default) replaces passwords, tokens and keys printed on screen with `***` before they are given to the AI tool. The terminal screen and log files are not changed.

- Hidden: name=value pairs such as `password=…` and `token: …`, the `Authorization` header, passwords inside URLs (`user:***@host`), options such as `--password …`, AWS, GitHub and Slack token shapes, and private key blocks.
- Regular expressions entered in **More patterns to mask**, one per line, are hidden too. Example: `CUST-\d{6}`
- **Only common shapes are caught.** A value printed without a name, or re-encoded with `base64` or `od`, is not hidden. It is still safer not to show AI the panes where you work with secrets.

### Good to know

- Connections are accepted **only from this PC** (127.0.0.1). Other PCs cannot connect, and the token in the registration command must match. Do not show the command to others. If it leaked, click [New token] and register again.
- **Only sessions with Show to AI turned on** can be read. Turning on **Show all sessions to AI** in Settings makes every open session readable.
- For a session shown to AI, **the text on its screen is passed as is** to the AI tool. Secret hiding replaces common shapes with `***` but does not catch everything — do not turn it on for panes where you print secrets on screen, for example with `cat .env`.
- Text coming from a server may contain sentences meant to trick the AI. DariTerm itself only allows reading, but keep the AI tool's confirmation prompts on so it does not act on such sentences elsewhere.
- Output is collected in memory **from the moment you enable** the AI connection, the most recent **5,000 lines** per session. The earlier output still on screen (scrollback) at that moment is handed over too. Older output is read from the output log file — turn it on in Settings > Logs and the AI tool reads and searches that file. Turning the AI connection off deletes the collected lines.
- Colors (ANSI) are removed; only text is passed. The screens of full-screen programs such as vim, less or top are skipped and replaced by a single marker line.
- In a Windows local terminal (PowerShell), the prompt in front of a command line (`PS C:\…>`) may be missing because of how the input line is redrawn. The command you typed and its output are passed as they are.
- While DariTerm is **locked**, nothing can be read. While DariTerm is not running, the AI tool cannot connect.
- If another program is using the port (47821 by default) you will see "Cannot listen". Change the port and register again.
- A record of what the AI tool read (time, tool, session name, line count) is kept in `mcp-access.log` in the data folder. The content itself is not recorded. If you allowed control, the commands it ran and the paths it used are recorded too.
- To remove the registration, run `claude mcp remove dariterm` in a terminal (`gemini mcp remove --scope user dariterm` for Gemini). For Codex, delete the three `[mcp_servers.dariterm]` lines you pasted into `.codex/config.toml`.

## Importing from other apps {#import}

**[Import]** in the sidebar. Check what you want and click [Import n].

| From | What is imported |
|---|---|
::: win
| PuTTY | Saved sessions (SSH, Telnet, serial), encoding, key file |
:::
::: mac
| PuTTY | Exists only on Windows; not read on a Mac |
:::
| SecureCRT | Session folder and its folder structure, port forwarding, firewall sessions (jump servers) |
| Xshell | Export file (.xts) or session files (.xsh) / session folder, port forwarding |
| ssh config | Host blocks, IdentityFile, forwards, **ProxyJump (multiple hops)**, **ProxyCommand** |
| AWS EC2 | Instances in all regions; private-IP servers go through a bastion in the same VPC |

- **ProxyJump with several hops**: `ProxyJump a,b` is linked as target → b → a (the target's jump server is b, b's is a). Each hop must be in the import list or among existing servers. Jump servers of existing servers are not changed; you are told instead.
- **ProxyCommand**: becomes the server's proxy command. If ProxyJump is also set, ProxyJump is used.
- **Login scripts**: SecureCRT sessions with Logon Actions (Expect/Send) turned on get a "not imported" note. Add them again in Server editor > Automation.
- Passwords are not imported. Enter and save them once on first connect.

## Backup and sync {#sync}

- **Backup**: Settings > Backup > [Export backup]. On another PC, [Import backup] and unlock with the original PC's app lock password.
- **git sync**: enter a **private** git repository in Settings > git sync to keep server lists, settings and commands in step across PCs. Only one file encrypted with the app lock password is uploaded. Authentication uses this PC's git setup (SSH key, credential helper).

## Shortcuts {#shortcuts}

In Settings > **Shortcuts** you can change or clear the key of each command. Turning off "Use shortcuts" disables all app shortcuts so those keys go to the terminal (server) — useful when they clash with vi or tmux. Choosing a key used by another command clears that command's key.

![Settings > Shortcuts](shortcuts.png)

| Default key | Action |
|---|---|
| Ctrl+K | Quick connect |
| Ctrl+Alt+T | New local terminal |
| Ctrl+Shift+W | Close pane |
| Ctrl+Shift+D / E | Same server to the right / below |
| Alt+arrow keys | Move between panes |
| Ctrl+Shift+Enter | Maximize pane |
| Ctrl+Tab / Ctrl+1–9 | Switch tabs |
| Ctrl+Shift+F | Find in terminal |
| Ctrl+Shift+S | SFTP panel |
| Ctrl+Shift+B | Broadcast input |
| Ctrl+Shift+L | Show/hide server list |
| Ctrl+= / - / 0 | Font size |
::: win
| F11 | Maximize/restore window |
:::
::: mac
| ⌃⌘F | Full screen (Window menu) |
| ⌘Q / ⌘H / ⌘M | Quit / Hide / Minimize (menu bar, fixed) |
:::
| (no key) | Macro record / run again / stop |

Paste (Ctrl+V, Ctrl+Alt+V) and copy (Ctrl+Shift+C) cannot be changed and keep working with shortcuts off.

## Settings at a glance {#settings}

Settings (the gear) are saved as soon as you change them.

![Settings > Appearance](settings.png)

| Section | Contents |
|---|---|
| Appearance | Language, theme, terminal colors, font, cursor, bell, remember window size, maximum panes |
| Input | Copy/paste behavior, multi-line paste confirmation, production command warning and patterns |
| Shortcuts | Key per command, use shortcuts |
::: win
| Output rules | Keyword highlighting, output triggers, Windows notifications |
:::
::: mac
| Output rules | Keyword highlighting, output triggers, macOS notifications |
:::
| File transfer | Server folder for uploaded images, upload cleanup, temp folder for server-to-server copy, ZMODEM |
| Connection | Reconnect when disconnected, restore last layout, server monitor interval, merged log lines kept |
| Logs | Output log and its options |
| AI connection | Letting AI tools such as the claude CLI read session output (MCP), port, registration command, Let AI control sessions, default control level per environment, masking secrets |
::: win
| git sync / Security / Backup / About | Sync; auto lock, Windows sign-in, saved accounts; backup; version, license, update check |
:::
::: mac
| git sync / Security / Backup / About | Sync; auto lock, macOS Keychain, saved accounts; backup; version, license, data folder |
:::

## Personal, business and updates {#license}

- **Personal** use (learning, personal projects, hobbies) is free with no time limit.
- **Business** use (work for a company, institution or organization) needs a license per user after a 30-day evaluation. Paste the key in Settings > About > Usage and click [Apply].
::: win
- **Check for updates**: Settings > About > [Check for updates]. The Microsoft Store version updates through the Store; the installer version opens the new release page.
:::
::: mac
- **Updates**: the Mac version does not check by itself. Download the new zip from the release page and replace the app in Applications (→ Using DariTerm on a Mac).
:::
- Purchases: soli97403@gmail.com

## FAQ {#faq}

Each question is a separate card. Type a word in the search box to see only the topics that contain it.

Q: My connection keeps dropping.
Keep Settings > Connection "Reconnect when disconnected" on. A shorter keepalive interval in Server editor > Advanced can stop firewalls from cutting idle connections. The reason is shown in the terminal.

Q: I want server work to keep running when I close the window.
Server editor > Advanced > Keep session (tmux).

Q: I want to know when a build in another tab finishes.
::: win
Add an output trigger for text like `BUILD SUCCESS` with notify on. With the app in the background you also get a Windows notification.
:::
::: mac
Add an output trigger for text like `BUILD SUCCESS` with notify on. With the app in the background you also get a macOS notification.
:::

Q: I want the `su -` password typed automatically.
In the login script, choose your su password item in [Vault value] on the step waiting for `password`. You don't write the password in the send text, and it is not stored as plain text.

Q: SSH does not work behind the company proxy.
Choose HTTP or SOCKS5 in Server editor > Advanced > Connect through a proxy, or use your company's tunnel program (`ssh -W`, `cloudflared`…) as a proxy command. `%h` becomes the server address, `%p` the port and `%r` the user name.

Q: How much went through a port forward?
Click the `⇄ N` button in the pane header to see bytes sent and received per forward (since connecting).

Q: How much did this session send and receive?
The `↑ … ↓ …` on the right of the pane header shows bytes sent (input) and received (output) since the session opened. Hover it for exact values. It keeps counting across reconnects; SFTP and port forwards are counted separately. It is hidden in narrow panes (header 360px or less) — widen the pane or maximize it (Ctrl+Shift+Enter).

Q: The app locks while the screen saver is on.
::: win
The app locks only when Windows itself is locked. If it still locks, check Settings > Security > Auto-lock (minutes): the idle time also locks the app.
:::
::: mac
The app locks only when the Mac screen is actually locked. If it still locks, check Settings > Security > Auto-lock (minutes): the idle time also locks the app.
:::

Q: My PPK key is not read.
Check the passphrase. If it still fails, convert it with PuTTYgen > Conversions > Export OpenSSH key.

Q: Is my information sent anywhere?
No. Server lists, passwords, keys and license checks are all handled on this PC only (with git sync on, only the encrypted file goes to your own repository).
