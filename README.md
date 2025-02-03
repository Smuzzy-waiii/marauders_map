# marauders-map

A tool used to evaluate Cloud Computing (course) Labs. 
Works by setting up ngrok tunnels to the Docker/Kubernetes API server and other required ports on the students computer and making sure that the right resources are created and configured properly.

## Setup
```bash
#Run locally in IDE
go run .

#Build a binary
go build .
```

## Testing
Use `insomnia.json` to make http calls to the server and pls keep it updated as endpoints get added / updated