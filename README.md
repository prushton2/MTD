# MTD
Matrix to Discord bridge

## Reasoning
Matrix's official bridge is old and outdated. It doesnt support rooms past v10, requires authenticated media off, and doesnt support replies well. I decided to make this bridge to solve those problems in my community, and heres how to make it work for you aswell.

## Setup
In order to set this up, you must host your own matrix homeserver and a discord bot. If you are banned on discord, a friend's discord bot token will suffice aswell. The bot requires permission >= 100 on the matrix rooms and administrator on the discord server you want to bridge. All Matrix rooms must be unencrypted to bridge.

### Docker
The recommended setup is docker compose. This is a sample service entry.
```yaml
  mtd:
    image: ghcr.io/prushton2/mtd:latest # pin this to a major version!
    ports:
      - 9005:9005 # Synapse push event port
      - 9006:9006 # Media server port
    environment:
      - DISCORD_BOT_TOKEN=<discord bot token>
      - HOMESERVER_DOMAIN=matrix.example.com
      - HOMESERVER_URL=https://matrix.example.com
      - MEDIA_SERVER_URL=https://mtd.example.com

      - DB=<sqlite or postgres>
      
      - SQ_FILENAME= # Only required by DB=sqlite

      - PG_USER=     # Only required by DB=postgres
      - PG_PASSWORD= # Only required by DB=postgres
      - PG_DBNAME=   # Only required by DB=postgres
      - PG_HOST=     # Only required by DB=postgres
      - PG_PORT=     # Only required by DB=postgres
    volumes:
      - ./mtd-data:/data
```


### Matrix Homeserver
In your `homeserver.yaml`, add this line
```yaml
app_service_config_files:
  - "/data/mtd.yaml"
```
and make a file called `mtd.yaml`
```yaml
as_token: <generate your own random string to put here>
hs_token: <generate your own random string to put here>
id: mtd-bot
namespaces:
  users:
    - exclusive: true
      regex: '@_mtd_.+:localhost'
protocols:
  - discord
rate_limited: false
sender_localpart: _mtd_bot
url: 'http://mtd:9005'
```
Place this file in **both** the same directory as homeserver.yaml and `./mtd-data`.

### Media Server
Since this bridge allows you to enable authenticated media, there needs to be a place for matrix avatars to be stored publicly. This means anyone can access your matrix avatar if you use a bridged room. This is the only media that is accessible outside the server. `9006` is used to serve media, so add a rule that exposes `9006` to the internet. Make sure to pass that URL into the docker config, so it can properly assemble the URLs for Discord.

### Discord
Invite the discord bot associated with the token to any server you want to bridge. The bot needs webhook permissions, and message content intent.

### Bridging
If the bridge prints "Discord Connected" and "Matrix Connected", you are good to go! To bridge, do the following:
* Identify a Discord channel and Matrix room you want to bridge
* Copy the Discord channel ID
* In the Matrix room, type `!mtd bridge <channel id>`
* The Discord channel will ask for approval
* Type `/bridge approve` or `/bridge deny` in Discord to approve or deny the request
* Test the bridging works!
To unbridge, use `/bridge remove` in the Discord server

### Features and Compromises
* Replies
    * Messages can be replied to and a proper reply will appear in both discord and matrix
    * Discord webhooks dont support replies, so they stick with prepending the message instead
* Editing
    * Edits to messages will appear on both sides flawlessly
* Media
    * Media is kept private, being downloaded and reuploaded by the bridge
    * This breaks on media too large to upload to discord, which is a compromise I am willing to make
* Users
    * Each user gets their own static account, with their username and pfp updating
    * Webhooks are made once per channel and are cleaned up on unbridging
* Rooms
    * Rooms must be unencrypted, however if youre bridging to discord i cant imagine you care too much about this
    * Room versions up to 12 (and probably beyond) are supported


## Architecture

* `types/` Contains "agnostic types". These types are an intermediate between matrix and discord, 
* `discord/` Contains all files pertaining to receiving and sending messages from a discord bot
* `matrix/` Contains all files pertaining to receiving and sending messages from the matrix bot
* `/processor/` Receives incoming events from discord or matrix and maps them to the agnostic type. Agnostic types include publicly accessible URLs for media (if applicable)
* `/sender/` sends an agnostic type as a matrix or discord message. Agnostic types include publicly accessible URLs for media (if applicable)
