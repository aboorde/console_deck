import os
import json
import subprocess
import webbrowser
import serial
import serial.tools.list_ports
import time
from pynput.keyboard import Key, Controller

BAUDRATE = 9600

SCRIPT_DIR = os.path.dirname(os.path.abspath(__file__))
CONFIG_FILE = os.path.join(SCRIPT_DIR, "config.json")

# Keyboard controller for media keys
keyboard = Controller()

# Internal state for VOLUME
last_volume_value = 0
is_muted = False


def find_arduino_port():
    """Auto-detect Arduino serial port."""
    ports = serial.tools.list_ports.comports()
    for port in ports:
        # Arduino usually shows as ttyACM* or ttyUSB* on Linux, or COM* on Windows
        desc = port.description or ""
        if "Arduino" in desc or "ttyACM" in port.device or "ttyUSB" in port.device:
            return port.device
        # Also check for CH340/CH341 (common Arduino clone chips)
        if "CH340" in desc or "CH341" in desc:
            return port.device
    return None


def load_config():
    print(f"[DEBUG] Loading config from: {CONFIG_FILE}")
    if os.path.exists(CONFIG_FILE):
        with open(CONFIG_FILE, "r") as f:
            config = json.load(f)
            print("[DEBUG] Config loaded:", json.dumps(config, indent=2))
            return config
    else:
        print("[DEBUG] Config file not found, creating default config.")
        config = {}
        for i in range(1, 10):
            config[f"BUTTON_{i}"] = {"type": "none", "value": ""}
        config["BUTTON_1"] = {"type": "link", "value": "https://www.youtube.com"}
        return config


def execute_action(action):
    if action["type"] == "link" and action["value"]:
        webbrowser.open(action["value"])
    elif action["type"] == "exe" and action["value"]:
        try:
            subprocess.Popen(action["value"], shell=True)
        except Exception as e:
            print("Error opening executable:", e)
    else:
        print("No action defined")


def listen_serial(config):
    port = find_arduino_port()
    if not port:
        print("[ERROR] Arduino not found. Available ports:")
        for p in serial.tools.list_ports.comports():
            print(f"  {p.device}: {p.description}")
        print("\nMake sure you have permission to access serial ports:")
        print("  sudo usermod -a -G dialout $USER")
        print("Then log out and back in.")
        return

    try:
        with serial.Serial(port, BAUDRATE, timeout=1) as ser:
            print(f"Connected to {port}")
            while True:
                line = ser.readline().decode('utf-8').strip()
                if line:
                    print("Received:", line)
                    if line.startswith("VOLUME_"):
                        value = line.replace("VOLUME_", "")
                        handle_volume(value)
                    elif line == "MUTE":
                        handle_mute()
                    elif line == "MEDIA":
                        handle_media()
                    elif line in config:
                        execute_action(config[line])
    except Exception as e:
        print(f"[ERROR] Serial port: {e}")
        time.sleep(5)
        listen_serial(config)


def simulate_keypress(key):
    """Simulate a media key press using pynput."""
    keyboard.press(key)
    keyboard.release(key)


def handle_volume(value):
    global last_volume_value
    try:
        val = int(value)
        delta = val - last_volume_value
        if delta != 0:
            key = Key.media_volume_up if delta > 0 else Key.media_volume_down
            for _ in range(abs(delta)):
                simulate_keypress(key)
            print(f"[DEBUG] Volume adjusted by {delta}")
        last_volume_value = val
    except ValueError:
        print("[ERROR] Invalid volume value:", value)


def handle_mute():
    global is_muted
    simulate_keypress(Key.media_volume_mute)
    is_muted = not is_muted
    print(f"[DEBUG] Mute toggled -> {'ON' if is_muted else 'OFF'}")


def handle_media():
    simulate_keypress(Key.media_play_pause)
    print("[DEBUG] Media play/pause triggered")
