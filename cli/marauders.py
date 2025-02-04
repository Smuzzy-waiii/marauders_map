#  _____   ____    _   _  ____ _______   ______ _____ _____ _______
# |  __ \ / __ \  | \ | |/ __ \__   __| |  ____|  __ \_   _|__   __|
# | |  | | |  | | |  \| | |  | | | |    | |__  | |  | || |    | |
# | |  | | |  | | | . ` | |  | | | |    |  __| | |  | || |    | |
# | |__| | |__| | | |\  | |__| | | |    | |____| |__| || |_   | |
# |_____/ \____/  |_| \_|\____/  |_|    |______|_____/_____|  |_|
import subprocess
import time

import requests
import sys

BASE_URL = "http://localhost:8080"

print("Welcome to Marauders!\n")

print("This is an automatic evaluator for CC labs. We will check that you have done the steps as you as doing them.")
print("Which means you don't have to take screenshots anymore, Hurray!\n")

print("Make sure to come back here and hit enter after every step to proceed.")
print("Please remember to do this as in the worst case if you forget you might have to redo the whole labs\n")

print("===This is a new tool and we are testing it out. If you find any issues, please contact your nearest TA!===\n")

SRN = str(input("Please Input your SRN: "))
LAB_NUM_STR = input("Please Enter Lab Number: ")

try:
    LAB_NUM = int(LAB_NUM_STR)
except ValueError:
    print("Error: Lab Number must be an Integer")
    sys.exit()

ngrok_resp = requests.get(f"{BASE_URL}/lab/{LAB_NUM}/ngrok-urls")
if ngrok_resp.status_code != 200:
    print("Something went wrong getting the lab. Are you sure you have entered a valid kab number?")
    sys.exit()
ngrok_tunnels = ngrok_resp.json()

# Function to get ngrok public URLs via the API
def get_ngrok_url():
    try:
        # ngrok API URL
        api_url = 'http://localhost:4040/api/tunnels'

        # Fetch the tunnel information
        response = requests.get(api_url)
        data = response.json()

        # Extract public URLs (looking for first tunnel)
        tunnels_info = data.get('tunnels', [])
        print(tunnels_info)
        if tunnels_info:
            public_url = tunnels_info[0]['public_url']
            return public_url
        else:
            print("Error: No tunnels found.")
            return None
    except Exception as e:
        print(f"Error accessing ngrok API: {e}")
        return None

# Function to start an ngrok tunnel
def start_ngrok_tunnel(service_name, protocol, port):
    # Create the ngrok command to tunnel the given service
    command = ['ngrok', protocol, str(port)]

    # Start ngrok as a subprocess
    print(f"Starting ngrok tunnel for {service_name} on {protocol}://localhost:{port}")
    process = subprocess.Popen(command, stdout=subprocess.PIPE, stderr=subprocess.PIPE)

    # Give ngrok some time to establish the tunnel and register with the local API
    time.sleep(4)

    # Now, we fetch the URL from ngrok's API
    ngrok_url = get_ngrok_url()

    return process, ngrok_url

# Function to start all ngrok tunnels in parallel
def start_all_tunnels(tunnels):
    processes = []
    urls = {}

    for service_name, details in tunnels.items():
        process, public_url = start_ngrok_tunnel(service_name, details['protocol'], details['port'])
        processes.append(process)
        urls[service_name] = public_url

    return processes, urls

# Function to handle graceful shutdown
def graceful_shutdown(processes):
    print("\nShutting down tunnels...")
    for process in processes:
        process.terminate()
    for process in processes:
        process.wait()
    print("Tunnels stopped. Exiting program.")
    exit(0)

print(start_all_tunnels(ngrok_tunnels))