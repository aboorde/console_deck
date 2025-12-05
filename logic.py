import os
import json
import subprocess
import webbrowser
import serial
import time
import ctypes

ARDUINO_PORT = "COM11"
BAUDRATE = 9600

SCRIPT_DIR = os.path.dirname(os.path.abspath(__file__))
CONFIG_FILE = os.path.join(SCRIPT_DIR, "config.json")

# Selected button state
selected_button = None

# Internal state for VOLUME
last_volume_value = 0
is_muted = False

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

def save_config(config):
    with open(CONFIG_FILE, "w") as f:
        json.dump(config, f, indent=2)

def execute_action(action):
    if action["type"] == "link" and action["value"]:
        webbrowser.open(action["value"])
    elif action["type"] == "exe" and action["value"]:
        try:
            subprocess.Popen(action["value"])
        except Exception as e:
            print("Error opening executable:", e)
    else:
        print("No action defined")

def listen_serial(config):
    try:
        with serial.Serial(ARDUINO_PORT, BAUDRATE, timeout=1) as ser:
            print(f"Connected to {ARDUINO_PORT}")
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

def simulate_keypress(vk_code):
    KEYEVENTF_EXTENDEDKEY = 0x0001
    KEYEVENTF_KEYUP = 0x0002
    ctypes.windll.user32.keybd_event(vk_code, 0, KEYEVENTF_EXTENDEDKEY, 0)
    ctypes.windll.user32.keybd_event(vk_code, 0, KEYEVENTF_EXTENDEDKEY | KEYEVENTF_KEYUP, 0)

def handle_volume(value):
    global last_volume_value
    try:
        val = int(value)
        delta = val - last_volume_value
        if delta != 0:
            vk = 0xAF if delta > 0 else 0xAE  # VK_VOLUME_UP / VK_VOLUME_DOWN
            for _ in range(abs(delta)):
                simulate_keypress(vk)
            print(f"[DEBUG] Volume adjusted by {delta}")
        last_volume_value = val
    except ValueError:
        print("[ERROR] Invalid volume value:", value)

def handle_mute():
    global is_muted
    simulate_keypress(0xAD)  # VK_VOLUME_MUTE
    is_muted = not is_muted
    print(f"[DEBUG] Mute toggled -> {'ON' if is_muted else 'OFF'}")

def handle_media():
    simulate_keypress(0xB3)  # VK_MEDIA_PLAY_PAUSE
    print("[DEBUG] Media play/pause triggered")

def select_button(btn):
    global selected_button
    selected_button = btn
    print(f"[DEBUG] Selected button: BUTTON_{btn}")

def deselect_button():
    global selected_button
    selected_button = None

def get_selected_button():
    return selected_button
