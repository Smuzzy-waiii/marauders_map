import subprocess
import time

p = subprocess.Popen(
    ["bore", "local", "5050", "--to", "172.236.173.224"],
    stdout=subprocess.PIPE,
    stderr=subprocess.PIPE,
    text=True
)

# Optionally, print initial output
print(p.stdout.readline())  # Read first line of output if needed
print(p.stdout.readline())
# Process runs in the background