# MTD
Matrix to Discord bridge

## Architecture

* `types/` Contains "agnostic types". These types are an intermediate between matrix and discord, 
* `discord/` Contains all files pertaining to receiving and sending messages from a discord bot
* `matrix/` Contains all files pertaining to receiving and sending messages from the matrix bot
* `/processor/` Receives incoming events from discord or matrix and maps them to the agnostic type
* `/sender/` sends an agnostic type as a matrix or discord message
