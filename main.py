from logic import load_config, listen_serial


def main():
    config = load_config()
    listen_serial(config)


if __name__ == "__main__":
    main()
