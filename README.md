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
<img width="623" height="74" alt="image" src="https://github.com/user-attachments/assets/0507f45f-2601-4291-9f1c-ca25312e15a2" />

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
<img width="627" height="141" alt="image" src="https://github.com/user-attachments/assets/d7065477-a654-43c4-9fab-763d5d2fb413" />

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
<img width="1837" height="897" alt="image" src="https://github.com/user-attachments/assets/8716fae0-b987-44f2-8646-1c3fb299aebc" />

---

---
<img width="824" height="464" alt="image" src="https://github.com/user-attachments/assets/6e11c576-06b2-4ed6-ab24-adbae9e65b58" />


<img width="839" height="504" alt="image" src="https://github.com/user-attachments/assets/9eb4b9a5-5ee9-4398-b65c-071e05e2dedc" />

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
<img width="1805" height="545" alt="image" src="https://github.com/user-attachments/assets/0bf1a0bb-e650-4cf8-8734-e8b8c5196bdd" />


         <img width="1669" height="694" alt="image" src="https://github.com/user-attachments/assets/87548a72-8e3a-4b7e-80ca-4a5496fd2256" />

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
<img width="722" height="537" alt="image" src="https://github.com/user-attachments/assets/644269d3-6786-4f31-9b9d-e799dcc8e767" />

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


