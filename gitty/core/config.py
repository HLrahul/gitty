import os


def read_config(repo_root):
    config_path = os.path.join(repo_root, ".gitty", "config")
    config = {}
    if not os.path.exists(config_path):
        return config

    with open(config_path, "r") as f:
        for line in f:
            line = line.strip()
            if not line or line.startswith("#"):
                continue
            parts = line.split("=", 1)
            if len(parts) == 2:
                config[parts[0].strip()] = parts[1].strip()
    return config


def write_config(repo_root, config):
    config_path = os.path.join(repo_root, ".gitty", "config")
    with open(config_path, "w") as f:
        for k, v in config.items():
            f.write(f"{k}={v}\n")
