# RabbitMQ Cluster Operator — Helm Workshop en Azure AKS

Práctica completa de despliegue de infraestructura Kubernetes en Azure usando Terraform, Helm y el patrón Operador, con aplicaciones Go como productor y consumidor de mensajes RabbitMQ.

---

## ¿Qué se construyó?

Un stack completo que demuestra el ciclo de vida de una aplicación distribuida en Kubernetes:

1. **Infraestructura en Azure** aprovisionada con Terraform (AKS + ACR + red)
2. **RabbitMQ Cluster Operator** instalado vía Helm, que gestiona clústeres RabbitMQ como recursos de Kubernetes
3. **Clúster RabbitMQ de 3 nodos** creado declarativamente con un CRD
4. **Producer y Consumer en Go** desplegados como Deployments en Kubernetes
5. **Experimentos de resiliencia** para observar el comportamiento del sistema ante fallos

---

## Arquitectura

```
┌─────────────────────────────────────────────────────────────────┐
│  Azure AKS — namespace: rabbitmq-system                         │
│                                                                 │
│  ┌─────────────┐     ┌──────────────────────────────────────┐  │
│  │  Operador   │────▶│  RabbitmqCluster (CRD)               │  │
│  │  (1 Pod)    │     │  ┌────────────┐ ┌────────────┐       │  │
│  └─────────────┘     │  │ server-0   │ │ server-1   │  ...  │  │
│                      │  └────────────┘ └────────────┘       │  │
│                      └──────────────────────────────────────┘  │
│                                    ▲              ▲            │
│  ┌─────────────┐    publica        │   consume    │            │
│  │  Producer   │──────────────────▶│              │            │
│  │  (Go)       │                   │  Cola:ordenes│            │
│  └─────────────┘                   │              │            │
│                                    │   ┌──────────┴──────┐    │
│                                    │   │  Consumer (Go)   │    │
│                                    │   └─────────────────┘    │
└─────────────────────────────────────────────────────────────────┘
         │
         │ ACR Pull
         ▼
┌─────────────────┐
│  Azure ACR      │  almacena imágenes Docker del producer y consumer
└─────────────────┘
```

---

## Stack tecnológico

| Herramienta | Versión | Rol |
|---|---|---|
| Terraform | >= 1.5 | Aprovisionamiento de infraestructura Azure |
| Azure AKS | K8s latest stable | Clúster Kubernetes administrado |
| Azure ACR | SKU Basic | Registro de imágenes Docker |
| Helm | 3.x | Gestor de paquetes para Kubernetes |
| RabbitMQ Cluster Operator | v2.19.1 | Operador que gestiona clústeres RabbitMQ |
| RabbitMQ | 3.x | Message broker |
| Go | 1.22 | Lenguaje de las apps producer/consumer |
| amqp091-go | v1.10.0 | Cliente AMQP para Go |

---

## Prerrequisitos

- Suscripción de Azure activa
- Azure CLI instalado y autenticado (`az login`)
- Terraform >= 1.5
- Helm 3.x
- kubectl
- Docker Desktop

---

## Estructura del proyecto

```
.
├── terraform/
│   ├── versions.tf       — versiones de providers (azurerm, random)
│   ├── variables.tf      — parámetros configurables
│   ├── main.tf           — provider + Resource Group
│   ├── network.tf        — VNet y subnet
│   ├── aks.tf            — clúster AKS
│   ├── acr.tf            — Azure Container Registry + rol AcrPull
│   └── outputs.tf        — comandos de conexión y datos del ACR
├── rabbitmq-cluster-operator/
│   ├── Chart.yaml
│   ├── values.yaml
│   ├── crds/
│   └── templates/
├── apps/
│   ├── producer/
│   │   ├── main.go
│   │   ├── go.mod
│   │   └── Dockerfile
│   └── consumer/
│       ├── main.go
│       ├── go.mod
│       └── Dockerfile
└── manifests/
    ├── rabbitmq-cluster.yaml   — definición del clúster RabbitMQ
    ├── producer.yaml           — Deployment del producer
    └── consumer.yaml          — Deployment del consumer
```

---

## Paso a paso

### 1. Levantar infraestructura

```bash
cd terraform
terraform init
terraform plan
terraform apply
```

Configurar kubectl:
```bash
az aks get-credentials --resource-group rg-helm-workshop --name aks-helm-workshop --overwrite-existing
kubectl get nodes
```

### 2. Instalar el operador con Helm

```bash
helm install rabbitmq-operator ./rabbitmq-cluster-operator \
  --namespace rabbitmq-system \
  --create-namespace
```

### 3. Crear el clúster RabbitMQ

```bash
kubectl apply -f manifests/rabbitmq-cluster.yaml
kubectl get rabbitmqcluster -n rabbitmq-system
```

---
> **[CAPTURA: kubectl get rabbitmqcluster -n rabbitmq-system mostrando ALLREPLICASREADY=True]**
---

### 4. Construir y desplegar las apps Go

```bash
az acr login --name <nombre-acr>

docker build -t <acr-server>/producer:latest ./apps/producer
docker push <acr-server>/producer:latest

docker build -t <acr-server>/consumer:latest ./apps/consumer
docker push <acr-server>/consumer:latest

kubectl apply -f manifests/producer.yaml
kubectl apply -f manifests/consumer.yaml
```

### 5. Verificar pods y acceder a la UI

```bash
kubectl get pods -n rabbitmq-system
```

---
> **[CAPTURA: kubectl get pods -n rabbitmq-system con todos en Running]**
---

```bash
# Credenciales (PowerShell)
$enc = kubectl get secret rabbitmq-taller-default-user -n rabbitmq-system -o jsonpath='{.data.username}'
[System.Text.Encoding]::UTF8.GetString([System.Convert]::FromBase64String($enc))

$enc = kubectl get secret rabbitmq-taller-default-user -n rabbitmq-system -o jsonpath='{.data.password}'
[System.Text.Encoding]::UTF8.GetString([System.Convert]::FromBase64String($enc))

kubectl port-forward service/rabbitmq-taller -n rabbitmq-system 15672:15672
```

Abrir `http://localhost:15672`

---
> **[CAPTURA: UI de RabbitMQ con la cola "ordenes" activa]**
---

---
> **[CAPTURA: logs del producer enviando órdenes]**

> **[CAPTURA: logs del consumer procesando órdenes]**
---

---

## Experimentos

### Experimento 1 — Resiliencia del broker ante caída del consumer

```bash
kubectl scale deployment consumer -n rabbitmq-system --replicas=0
# observar la UI durante 30 segundos
kubectl scale deployment consumer -n rabbitmq-system --replicas=1
```

El producer continuó enviando sin interrupciones. Los mensajes se acumularon en la cola y al restaurar el consumer el backlog fue drenado completamente.

---
> **[CAPTURA: cola "ordenes" con mensajes acumulándose (Ready subiendo)]**

> **[CAPTURA: cola "ordenes" drenándose (Ready bajando a 0)]**
---

**Conclusión:** El broker desacopla completamente al producer del consumer. La caída de uno no afecta al otro.

---

### Experimento 3 — Auto-recuperación del operador

```bash
kubectl delete pod rabbitmq-taller-server-0 -n rabbitmq-system
kubectl get pods -n rabbitmq-system --watch
```

El operador recreó `server-0` en **~52 segundos** pasando por `Terminating → Init:0/1 → Running`. El consumer entró en `CrashLoopBackOff` al perder la conexión AMQP y se recuperó solo una vez que el nodo volvió a estar disponible.

---
> **[CAPTURA: kubectl get pods --watch mostrando la secuencia completa de recuperación]**
---

**Conclusión:** Dos mecanismos de auto-recuperación en acción simultánea: el operador gestiona RabbitMQ, Kubernetes gestiona las apps.

---

## Problemas encontrados y soluciones

| Problema | Causa | Solución |
|---|---|---|
| `ServiceCidrOverlapExistingSubnetsCidr` | AKS usaba el mismo CIDR que la VNet para sus Services internos | Definir `service_cidr`, `dns_service_ip` y `pod_cidr` explícitamente en `network_profile` |
| `OIDCIssuerFeatureCannotBeDisabled` | Azure habilitó OIDC automáticamente pero Terraform no lo reflejaba en el estado | Agregar `oidc_issuer_enabled = true` en `aks.tf` |
| `unauthorized` en `docker push` | ACR con `admin_enabled = false` requiere autenticación con la sesión de Azure CLI | Ejecutar `az acr login --name <acr>` antes del push |
| Consumer en `CrashLoopBackOff` | El proceso Go terminaba al perder la conexión AMQP en lugar de reconectarse | El comportamiento correcto es envolver la lógica de consumo en un loop de reconexión |

---

## Destruir la infraestructura

```bash
cd terraform
terraform destroy
```
