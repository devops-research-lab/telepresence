---
title: "Using Telepresence with Docker Compose"
hide_table_of_contents: true
---
# Telepresence Docker Compose Extensions

A Docker Compose file can contain extensions that Docker Compose ignores. The `telepresence compose` command functions similarly to `docker compose up`, but first processes any `x-telepresence` extensions present in the Docker Compose file or its overlays.

These extensions are particularly useful when you have a set of services defined in a Docker Compose file that mirrors services running in a cluster, and you want your local services to interact with remote services or vice versa. The Telepresence extensions enable your Compose services to either act as handlers when telepresence engage a remote service or temporarily act as proxies for remotely running services.

This documentation will give some examples on how to do this using the sample emoji app from the https://github.com/telepresenceio/emojivoto repository. This app is easy to deploy locally using `docker compose up` or remotely to a cluster using `kubectl apply --kustomize`. The examples assume that you have [installed](../install/manager.md) the Telepresence Traffic Manager in your cluster.

## Running the Emojivoto App

Let's ensure that we can deploy the application, both locally using docker compose and remotely in your cluster.

### Download the app

Clone the emojivoto git repository with the following command:
```console
$ git clone https://github.com/telepresenceio/emojivoto.git
$ cd emojivoto
```

### Use the app locally

```console
$ docker compose up
```

Now point your browser to http://localhost:8080/. The "Emoji Vote" page shows up. Try it out.

Tear down the local app.
```console
$ docker compose down
```

### Use the app remotely

#### Create the Cluster Resources

The cluster resources can be applied by running the following command:
```console
$ kubectl apply -k kustomize/deployment
namespace/emojivoto created
serviceaccount/emoji created
serviceaccount/voting created
serviceaccount/web created
service/emoji-svc created
service/voting-svc created
service/web-svc created
deployment.apps/emoji created
deployment.apps/vote-bot created
deployment.apps/voting created
deployment.apps/web created
```

Check that the pods are up and running with:
```console
$ kubectl -n emojivoto get pod
NAME                       READY   STATUS    RESTARTS   AGE
emoji-7d8d6fb869-wp5kc     1/1     Running   0          23s
vote-bot-766b9f68b-9bsqk   1/1     Running   0          23s
voting-7d49b58d7b-n7bc8    1/1     Running   0          23s
web-7cc498695b-7dtcl       1/1     Running   0          23s
```

Connect to the cluster and verify that the web service is functional. The `telepresence serve web` will start the browser with a URL that points to the "web" service:
```console
$ telepresence connect -n emojivoto --docker
 ✔ Connected to context minikube, namespace emojivoto (https://192.168.49.2:8443)           0.8s
$ telepresence serve web
```

## Extending with Telepresence

The `x-telepresence` extensions that control how the Docker Compose services interact with the cluster can be added directly to the `compose.yml` file. Telepresence supports five different types of extensions:

| Type      | Local service Behavior                                          | Similar to               |
|-----------|-----------------------------------------------------------------|--------------------------|
| connect   | Service has access to the cluster's resources (DNS and routing) | `telepresence connect`   |
| proxy     | Replaced with a proxy for a service in the cluster              | N/A                      |
| wiretap   | Receives wiretapped data from a service in the cluster          | `telepresence wiretap`   |
| ingest    | Acts as the handler for an ingested container the cluster       | `telepresence ingest`    |
| intercept | Acts as the handler for an intercepted service the cluster      | `telepresence intercept` |
| replace   | Replaces a remote service in the cluster                        | `telepresence replace`   |


### Extend With "proxy"

The original `compose.yaml` file contains this:

```yaml
services:
  web:
    image: ghcr.io/telepresenceio/emojivoto-web:0.1.0
    environment:
      - WEB_PORT=8080
      - EMOJISVC_HOST=emoji-svc:8080
      - VOTINGSVC_HOST=voting-svc:8080
      - INDEX_BUNDLE=dist/index_bundle.js
    ports:
      - "8080:8080"
    depends_on:
      - voting-svc
      - emoji-svc

  vote-bot:
    image: ghcr.io/telepresenceio/emojivoto-web:0.1.0
    entrypoint: emojivoto-vote-bot
    environment:
      - WEB_HOST=web:8080
    depends_on:
      - web

  emoji-svc:
    image: ghcr.io/telepresenceio/emojivoto-emoji-svc:0.1.0
    environment:
      - GRPC_PORT=8080
    ports:
      - "8081:8080"

  voting-svc:
    image: ghcr.io/telepresenceio/emojivoto-voting-svc:0.1.0
    environment:
      - GRPC_PORT=8080
    ports:
      - "8082:8080"
```

Let's assume that we don't want to run the "voting-svc" service locally. Instead, we want to replace it with a corresponding service that runs in the cluster. This can be achieved by injecting an x-telepresence "proxy" extension into the "voting-svc" service declaration:

```yaml
    x-telepresence:
      type: proxy
      namespace: emojivoto
      name: voting
```

The resulting file will then look like this:

```yaml
services:
  web:
    image: ghcr.io/telepresenceio/emojivoto-web:0.1.0
    environment:
      - WEB_PORT=8080
      - EMOJISVC_HOST=emoji-svc:8080
      - VOTINGSVC_HOST=voting-svc:8080
      - INDEX_BUNDLE=dist/index_bundle.js
    ports:
      - "8080:8080"
    depends_on:
      - voting-svc
      - emoji-svc

  vote-bot:
    image: ghcr.io/telepresenceio/emojivoto-web:0.1.0
    entrypoint: emojivoto-vote-bot
    environment:
      - WEB_HOST=web:8080
    depends_on:
      - web

  emoji-svc:
    image: ghcr.io/telepresenceio/emojivoto-emoji-svc:0.1.0
    environment:
      - GRPC_PORT=8080
    ports:
      - "8081:8080"

  voting-svc:
    x-telepresence:
      type: proxy
      namespace: emojivoto
      name: voting
    image: ghcr.io/telepresenceio/emojivoto-voting-svc:0.1.0
    environment:
      - GRPC_PORT=8080
    ports:
      - "8082:8080"
```

> [!TIP]
> Instead of modifying the original `compose.yaml` file, we can add a new file adjacent to it and call it `compose.override.yaml`. Docker compose will automatically merge this override with the `compose.yaml`. So, instead of modifying the original `compose.yaml` file, let's add a `compose.override.yaml` file with the following contents: 
>
> ```yaml
> services:
>  voting-svc:
>    x-telepresence:
>      type: proxy
>      namespace: emojivoto
>      name: voting
> ```

#### Running the Extended Sample

##### With `docker compose up`
Running with `docker compose up` will show no difference because the extensions are ignored. The output from `docker compose up` is similar to this:
```console
$ docker compose up
[+] Running 5/5
 ✔ Network emojivoto_default         Created                                          0.0s 
 ✔ Container emojivoto-voting-svc-1  Created                                          0.1s 
 ✔ Container emojivoto-emoji-svc-1   Created                                          0.1s 
 ✔ Container emojivoto-web-1         Created                                          0.0s 
 ✔ Container emojivoto-vote-bot-1    Created                                          0.0s 
Attaching to emoji-svc-1, vote-bot-1, voting-svc-1, web-1
voting-svc-1  | 2025/07/19 06:00:38 Starting grpc server on GRPC_PORT=[8080]
voting-svc-1  | 2025/07/19 06:00:38 Using failureRate [0.000000] and artificialDelayDuration [0s]
emoji-svc-1   | 2025/07/19 06:00:38 Starting grpc server on GRPC_PORT=[8080]
web-1         | 2025/07/19 06:00:39 Connecting to [voting-svc:8080]
web-1         | 2025/07/19 06:00:39 Connecting to [emoji-svc:8080]
web-1         | 2025/07/19 06:00:39 Starting web server on WEB_PORT=[8080] and MESSAGE_OF_THE_DAY=[]
vote-bot-1    | ✔ Voting for :prince:
voting-svc-1  | 2025/07/19 06:00:40 Voted for [:prince:], which now has a total of [1] votes
...
```
Terminate this run and also do a `docker compose down` to ensure that its services are removed.

##### With `telepresence compose`

Running with `telepresence compose` will discover the extension, connect to the cluster, modify an in-memory version of the compose file so that it no longer contains the "voting-svc" service, alter the DNS so that lookups for this service instead find the one in the cluster, and configure routing so that the "web" service still finds the "voting-svc" service. We can verify this using:
```console
$ telepresence compose
 ✔ Connected to context minikube, namespace emojivoto (https://192.168.49.2:8443)     2.4s 
 ✔ Proxied service voting-svc                                                         0.0s 
[+] Running 4/4
 ✔ Network emojivoto_default        Created                                           0.1s 
 ✔ Container emojivoto-emoji-svc-1  Created                                           0.0s 
 ✔ Container emojivoto-web-1        Created                                           0.0s 
 ✔ Container emojivoto-vote-bot-1   Created                                           0.0s 
Attaching to emoji-svc-1, vote-bot-1, web-1
emoji-svc-1  | 2025/07/19 05:42:39 Starting grpc server on GRPC_PORT=[8080]
web-1        | 2025/07/19 05:42:39 Connecting to [voting-svc:8080]
web-1        | 2025/07/19 05:42:39 Connecting to [emoji-svc:8080]
web-1        | 2025/07/19 05:42:39 Starting web server on WEB_PORT=[8080] and MESSAGE_OF_THE_DAY=[]
vote-bot-1   | ✔ Voting for :older_man:
vote-bot-1   | ✔ Voting for :100:
vote-bot-1   | ✔ Voting for :bulb:
...
```
We now see "Proxied service voting-svc" and then, in contrast to the output from a `docker compose up`, no further output from that service. The `vote-bot-1` continues to vote though, to it's obviously still talking to a `voting-svc`.

#### Conclusion
Using our Telepresence "proxy" extension, we have now successfully modified our setup so that the services in the docker compose file interact with a service in the cluster.

### Extend With "replace"

Our previous example used a proxy to replace a local service with a remote service. In this sample we will do the opposite. We will make the remote services talk to services in our docker compose file. In essence, we will let the remote `web-svc` and `vote-bot` use the `emoji-svc` and `vote-svc` that we run locally.

Our extensions look like this:
```yaml
services:
  emoji-svc:
    x-telepresence:
      type: replace
      namespace: emojivoto
      name: emoji
  voting-svc:
    x-telepresence:
      type: replace
      namespace: emojivoto
      name: voting
  vote-bot:
   profiles:
     - notEnabled
```

> [!NOTE]
> The last part:
> ```yaml
>   vote-bot:
>    profiles:
>      - notEnabled
> ```
> effectively disables the local `vote-bot` service so that only the vote-bot running in the cluster is active. It's optional, but it makes it easier to see what happens when we run the sample:

```console
$ telepresence compose
 ✔ Connected to context minikube, namespace emojivoto (https://192.168.49.2:8443)     2.8s 
[+] Engaging 2/2
 ✔ emoji-svc  Replaced service emoji-svc                                              2.0s 
 ✔ voting-svc Replaced service voting-svc                                             1.6s 
[+] Running 4/4
 ✔ Network emojivoto_default         Created                                          0.0s 
 ✔ Container emojivoto-voting-svc-1  Created                                          0.1s 
 ✔ Container emojivoto-emoji-svc-1   Created                                          0.1s 
 ✔ Container emojivoto-web-1         Created                                          0.1s 
Attaching to emoji-svc-1, voting-svc-1, web-1
emoji-svc-1   | 2025/07/20 04:39:38 Starting grpc server on GRPC_PORT=[8080]
voting-svc-1  | 2025/07/20 04:39:38 Starting grpc server on GRPC_PORT=[8080]
voting-svc-1  | 2025/07/20 04:39:38 Using failureRate [0.000000] and artificialDelayDuration [0s]
web-1         | 2025/07/20 04:39:38 Connecting to [voting-svc:8080]
web-1         | 2025/07/20 04:39:38 Connecting to [emoji-svc:8080]
web-1         | 2025/07/20 04:39:38 Starting web server on WEB_PORT=[8080] and MESSAGE_OF_THE_DAY=[]
voting-svc-1  | 2025/07/20 04:39:58 Voted for [:fax:], which now has a total of [1] votes
voting-svc-1  | 2025/07/20 04:39:59 Voted for [:doughnut:], which now has a total of [1] votes
voting-svc-1  | 2025/07/20 04:40:00 Voted for [:flight_departure:], which now has a total of [1] votes
```

We can observe that after an initial delay - caused by the remote vote bot reconnecting after the replacement of the vote-svc container - the votes arrive, even though no vote-bot is running locally. Furthermore, if we start a browser on http://localhost:8080 now, we see the same leaderboard as a browser started using `telepresence serve web-svc` which serves up the remote service.

In the cluster, the pods for the "voting" and "emoji" deployments have been replaced with traffic-agents that redirect all traffic to their corresponding "voting-svc" and "emoji-svc" Docker Compose service. We can easily verify this using:
```console
$ kubectl -n emojivoto get pod -l app=voting-svc -o jsonpath='{.items.*.spec.containers.*.name}'
traffic-agent
$ kubectl -n emojivoto get pod -l app=emoji-svc -o jsonpath='{.items.*.spec.containers.*.name}'
traffic-agent
```

#### Conclusion
Using our Telepresence "replace" extension, we have successfully modified our setup so that multiple services in the cluster have been replaced by services that run locally as part of our Docker Compose spec.
