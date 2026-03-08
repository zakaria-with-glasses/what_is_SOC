# WHAT IS SOC ??

in the context of cybersecurity SOC means: Security Operations Center. \
SOC focuses mainly on Monitoring and defending an organization IT infrastructure.\
Including Log fiels reviews and

---

## Infrastructure review

```mermaid
graph TD
    W[Watchdog0] --> S[Server]
    S -- "Response" --> C[Client]
    C -- "Request" --> S
```

here the client is flexible and only responsible for sending and recieving response from the server, but essentially the watchdog is a proxy that logs the requests to the server, can be used to monitor requests from and to the server.

### Client structure

- the client itself is just a simple html webpage requesting the ressource at 5000 nothing special!!

### Service structue

- for the service i used a simple fastAPI server that returns raw json in response. the goal is a simple PoC(Proof of Concept).

### watchdog0 structure

- here we come to the most important part. which will be developped in golang
  this service is esssentially a proxy that forwards requests from the user to the server and logs each request.\
  to make the proxy server, i will be using refs from one of the books i am currently reading\

"Black Hat Go" by Tom Steele, Chris Patten and Dan Kottmann.

since i just started reading this chapter, the following three hours will be used to understand the book's approach to implement a TCP proxy which i will myself use to make the watchdog that logs all request in a log file for further SOC analysis.\

we log everything to requests.log, here we get the logs in the watchdog0 which job is to just forward
