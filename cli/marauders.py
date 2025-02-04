#  _____   ____    _   _  ____ _______   ______ _____ _____ _______
# |  __ \ / __ \  | \ | |/ __ \__   __| |  ____|  __ \_   _|__   __|
# | |  | | |  | | |  \| | |  | | | |    | |__  | |  | || |    | |
# | |  | | |  | | | . ` | |  | | | |    |  __| | |  | || |    | |
# | |__| | |__| | | |\  | |__| | | |    | |____| |__| || |_   | |
# |_____/ \____/  |_| \_|\____/  |_|    |______|_____/_____|  |_|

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


