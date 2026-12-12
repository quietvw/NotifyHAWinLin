# NotifyHAWinLin

NotifyHAWinLin publishes a retained MQTT message when a computer starts in
Windows or Linux. It runs as a native service and retries the MQTT connection
until the message is published.

The default state topic is
`notifyhawinlin/<computer-name>/state`. The JSON payload contains
`computer_name`, `operating_system` (`Windows` or `Linux`), and `state`
(`online`), and `last_communication` (UTC in RFC 3339 format). The timestamp
updates on each successful MQTT publish. Set a custom `topic` in the
configuration if needed.

## Configuration

Edit `config.json` before starting the service:

```json
{
  "broker_host": "homeassistant.local",
  "broker_port": 1883,
  "username": "mqtt-user",
  "password": "your-mqtt-password",
  "tls": false,
  "computer_name": "",
  "topic": "",
  "client_id": ""
}
```

`broker_host` is required. The port defaults to 1883, or 8883 when `tls` is
enabled. TLS uses the system certificate store and requires a DNS name or IP
address that matches the broker certificate. An empty computer name uses the
operating system hostname; an empty client ID is generated automatically.
Keep the configuration file readable only by administrators and the service
account because it contains MQTT credentials.

For example, configure an MQTT sensor in Home Assistant to display the OS:

```yaml
mqtt:
  sensor:
    - name: "Office computer OS"
      state_topic: "notifyhawinlin/office-pc/state"
      value_template: "{{ value_json.operating_system }}"
    - name: "Office computer last communication"
      state_topic: "notifyhawinlin/office-pc/state"
      device_class: timestamp
      value_template: "{{ value_json.last_communication }}"
```

Replace `office-pc` with the sanitized computer name or use the topic you
configured. Home Assistant's MQTT integration must be connected to the same
broker.

## Configuration GUI

The GUI opens in the default browser and lets you edit MQTT settings, start,
stop, or restart the service, and inspect its recent logs. Saving settings
restarts a currently running service to apply them. The GUI is served only on
the local computer and uses a temporary access token.

On Linux, open **NotifyHAWinLin** from the applications menu (or run
`notifyhawinlin --gui`). It prompts for root access through PolicyKit; install
PolicyKit if `pkexec` is not available. On Windows, use **Configure
NotifyHAWinLin** from the Start menu and approve the Administrator elevation
prompt.

## Linux installation

Download and install the Debian package:

```sh
sudo dpkg -i notifyhawinlin_*_amd64.deb
sudo nano /etc/notifyhawinlin/config.json
sudo systemctl restart notifyhawinlin
```

The package enables the `notifyhawinlin` systemd service at boot. The GUI can
also be launched from the applications menu. Check
`systemctl status notifyhawinlin` and `journalctl -u notifyhawinlin` for
service status and logs.

## Windows installation

Run `NotifyHAWinLin-setup.exe` as an administrator. The installer creates the
automatic-start Windows service and places the configuration at
`%ProgramData%\NotifyHAWinLin\config.json`. Edit that file and then restart the
service from the Windows Services console or use the Start menu GUI. Service
logs are written to
`%ProgramData%\NotifyHAWinLin\notifyhawinlin.log`.

## Build

Run `go test ./...` and `go vet ./...`. The GitHub Actions workflow builds a
Debian package for Linux amd64 and a Windows amd64 installer, and publishes
both as workflow artifacts.
