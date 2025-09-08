## Replicaset

***example***
```yaml
apiVersion: apps/v1
kind: ReplicaSet
metadata:
  name: frontend
  labels:
    app: guestbook
    tier: frontend
spec:
  replicas: 3 # modify replicas according to your case
  selector:
    matchLabels:
      tier: frontend
  template: # pod template
    metadata:
      labels:
        tier: frontend
    spec:
      containers:
      - name: php-redis
        image: gcr.io/google_samples/gb-frontend:v3
```

```shell
k scale rs nginx --replicas 10
```
