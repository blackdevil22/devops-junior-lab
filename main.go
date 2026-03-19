package main

import (
	"embed"
	"html/template"
	"log"
	"net/http"
	"os"
)

//go:embed templates/*.html
var templatesFS embed.FS

//go:embed static/*
var staticFS embed.FS

type Task struct {
	ID       int
	Title    string
	Desc     string
	Hint     string
	Difficulty string
}

type Category struct {
	Slug  string
	Name  string
	Icon  string
	Color string
	Tasks []Task
}

var categories = []Category{
	{
		Slug: "aws", Name: "AWS Cloud", Icon: "☁️", Color: "#FF9900",
		Tasks: []Task{
			{1, "Utwórz instancję EC2", "Uruchom instancję EC2 typu t2.micro z Amazon Linux 2. Skonfiguruj Security Group pozwalającą na SSH (port 22) i HTTP (port 80).", "Użyj AWS Console → EC2 → Launch Instance. Pamiętaj o utworzeniu key pair do połączenia SSH.", "easy"},
			{2, "Skonfiguruj S3 Bucket", "Utwórz bucket S3 z wersjonowaniem. Wgraj do niego plik index.html i skonfiguruj static website hosting.", "aws s3 mb s3://nazwa-bucketa --region eu-central-1. Włącz wersjonowanie w Properties → Bucket Versioning.", "easy"},
			{3, "Utwórz VPC z subnets", "Zaprojektuj VPC z dwoma publicznymi i dwoma prywatnymi subnetami w dwóch Availability Zones. Skonfiguruj Internet Gateway i NAT Gateway.", "Zacznij od CIDR /16 (np. 10.0.0.0/16). Publiczne subnety potrzebują Route Table z trasą 0.0.0.0/0 → IGW. Prywatne → NAT GW.", "medium"},
			{4, "Wdróż aplikację na ECS Fargate", "Utwórz klaster ECS, Task Definition i Service z kontenerem nginx. Skonfiguruj Application Load Balancer.", "Potrzebujesz: Cluster, Task Definition (Fargate), Service z desired count=2, ALB z Target Group (typ IP).", "hard"},
			{5, "Skonfiguruj IAM Roles i Policies", "Utwórz IAM Role dla EC2, która pozwala na odczyt z konkretnego bucketa S3. Zastosuj zasadę least privilege.", "Utwórz Custom Policy z Action: s3:GetObject, s3:ListBucket i Resource ograniczonym do ARN konkretnego bucketa.", "medium"},
			{6, "Monitoring z CloudWatch", "Skonfiguruj CloudWatch Alarm, który wyśle powiadomienie SNS gdy CPU instancji EC2 przekroczy 80% przez 5 minut.", "Utwórz SNS Topic z subskrypcją email. Potem CloudWatch → Alarms → Create Alarm → EC2 → CPUUtilization.", "medium"},
		},
	},
	{
		Slug: "azure", Name: "Azure Cloud", Icon: "🔷", Color: "#0078D4",
		Tasks: []Task{
			{1, "Utwórz Virtual Machine", "Wdróż VM z Ubuntu Server w Azure. Skonfiguruj NSG (Network Security Group) i połącz się przez SSH.", "az vm create --resource-group myRG --name myVM --image Ubuntu2204 --admin-username azureuser --generate-ssh-keys", "easy"},
			{2, "Azure Blob Storage", "Utwórz Storage Account i kontener Blob. Wgraj pliki i skonfiguruj poziomy dostępu (Hot/Cool/Archive).", "az storage account create --name mystorageacc --resource-group myRG --location westeurope --sku Standard_LRS", "easy"},
			{3, "Virtual Network z subnets", "Zaprojektuj VNet z dwoma subnetami. Skonfiguruj NSG z regułami ruchu i Network Peering między dwoma VNetami.", "az network vnet create --name myVNet --resource-group myRG --address-prefix 10.0.0.0/16 --subnet-name frontend --subnet-prefix 10.0.1.0/24", "medium"},
			{4, "Azure App Service", "Wdróż aplikację webową na Azure App Service. Skonfiguruj deployment slots (staging/production) i swap.", "Użyj az webapp create, potem az webapp deployment slot create --slot staging. Deploy na staging i zrób swap.", "medium"},
			{5, "Azure DevOps Pipeline", "Utwórz pipeline CI/CD w Azure DevOps, który buduje obraz Docker i wdraża na Azure Container Instances.", "Utwórz azure-pipelines.yml z etapami: Build (docker build/push do ACR) i Deploy (az container create).", "hard"},
			{6, "Azure Monitor i Alerty", "Skonfiguruj Azure Monitor z alertami na metryki VM. Utwórz Action Group z powiadomieniem email.", "Azure Portal → Monitor → Alerts → New Alert Rule. Wybierz zasób VM, warunek (np. CPU > 80%), Action Group.", "medium"},
		},
	},
	{
		Slug: "terraform", Name: "Terraform", Icon: "🏗️", Color: "#7B42BC",
		Tasks: []Task{
			{1, "Pierwszy projekt Terraform", "Zainstaluj Terraform i utwórz pierwszy plik main.tf, który tworzy plik lokalny za pomocą providera 'local'.", "terraform { required_providers { local = { source = \"hashicorp/local\" } } } \nresource \"local_file\" \"hello\" { content = \"Hello DevOps!\" filename = \"hello.txt\" }", "easy"},
			{2, "Zmienne i Outputs", "Stwórz konfigurację Terraform ze zmiennymi (variables.tf), wartościami (terraform.tfvars) i outputami. Użyj różnych typów zmiennych.", "Użyj variable { type = string/number/list/map }. Output wyciąga wartości: output \"id\" { value = resource.name.id }", "easy"},
			{3, "Remote State w S3", "Skonfiguruj Terraform backend do przechowywania state w S3 bucket z DynamoDB table do lockowania.", "backend \"s3\" { bucket = \"my-tf-state\" key = \"terraform.tfstate\" region = \"eu-central-1\" dynamodb_table = \"tf-lock\" }", "medium"},
			{4, "Moduły Terraform", "Utwórz reużywalny moduł Terraform do tworzenia VPC z parametryzowanymi subnetami. Wywołaj go z dwóch różnych środowisk.", "Struktura: modules/vpc/main.tf, variables.tf, outputs.tf. Wywołanie: module \"vpc\" { source = \"./modules/vpc\" cidr = \"10.0.0.0/16\" }", "medium"},
			{5, "Terraform z Kubernetes", "Użyj Terraform provider kubernetes do wdrożenia Deployment i Service na klaster K8s.", "provider \"kubernetes\" { config_path = \"~/.kube/config\" } \nresource \"kubernetes_deployment\" \"app\" { ... }", "hard"},
			{6, "Terraform Import i State", "Zaimportuj istniejący zasób (np. EC2 instance) do Terraform state. Napisz odpowiadającą konfigurację HCL.", "terraform import aws_instance.example i-1234567890abcdef0. Potem terraform plan pokaże co trzeba dopasować w .tf.", "hard"},
		},
	},
	{
		Slug: "proxmox", Name: "Proxmox VE", Icon: "🖥️", Color: "#E57000",
		Tasks: []Task{
			{1, "Instalacja Proxmox VE", "Zainstaluj Proxmox VE na maszynie fizycznej lub w VM (nested virtualization). Skonfiguruj podstawowy dostęp do web UI.", "Pobierz ISO z proxmox.com. Przy instalacji ustaw IP statyczne. Web UI dostępne na https://IP:8006. Login: root.", "easy"},
			{2, "Tworzenie VM z ISO", "Utwórz maszynę wirtualną z Ubuntu Server. Skonfiguruj CPU, RAM, dysk i sieć. Zainstaluj system operacyjny.", "Kliknij Create VM. Ustaw: CPU 2 cores, RAM 2048MB, Disk 20GB (virtio), Network (virtio). Podłącz ISO i uruchom.", "easy"},
			{3, "Kontenery LXC", "Utwórz kontener LXC z template Debian/Ubuntu. Porównaj zużycie zasobów kontenera LXC vs pełnej VM.", "pveam download local debian-12-standard. Potem Create CT z template. LXC używa ~50MB RAM vs ~512MB dla VM.", "medium"},
			{4, "Backup i Restore", "Skonfiguruj automatyczny backup VM/kontenerów. Wykonaj backup, usuń VM i przywróć ją z backupu.", "Datacenter → Backup → Add. Ustaw schedule (np. daily 2:00). Storage: local. Mode: snapshot. Restore: vzdump restore.", "medium"},
			{5, "Klaster Proxmox", "Połącz dwa lub więcej nodów Proxmox w klaster. Skonfiguruj migrację VM między nodami (live migration).", "pvecm create nazwa-klastra na pierwszym nodzie. pvecm add IP-pierwszego na drugim. Shared storage wymagany do live migration.", "hard"},
			{6, "Cloud-Init Templates", "Utwórz template VM z cloud-init. Skonfiguruj automatyczne ustawianie hostname, SSH keys i sieci przy klonowaniu.", "Zainstaluj cloud-init w VM, przekonwertuj na template. Przy klonowaniu ustaw Cloud-Init: user, SSH key, IP config.", "hard"},
		},
	},
	{
		Slug: "kubernetes", Name: "Kubernetes", Icon: "⚙️", Color: "#326CE5",
		Tasks: []Task{
			{1, "Uruchom klaster z Minikube", "Zainstaluj minikube i kubectl. Uruchom lokalny klaster Kubernetes i wdróż pierwszy Pod z nginx.", "minikube start --driver=docker. Potem: kubectl run nginx --image=nginx --port=80. Sprawdź: kubectl get pods.", "easy"},
			{2, "Deployment i Service", "Utwórz Deployment z 3 replikami nginx i Service typu NodePort. Uzyskaj dostęp do aplikacji z przeglądarki.", "kubectl create deployment nginx --image=nginx --replicas=3. kubectl expose deployment nginx --type=NodePort --port=80.", "easy"},
			{3, "ConfigMap i Secret", "Utwórz ConfigMap z konfiguracją aplikacji i Secret z hasłem. Zamontuj je jako zmienne środowiskowe w Pod.", "kubectl create configmap app-config --from-literal=ENV=production. kubectl create secret generic db-pass --from-literal=password=s3cret.", "medium"},
			{4, "Persistent Volumes", "Utwórz PersistentVolume i PersistentVolumeClaim. Zamontuj wolumen w Pod z bazą danych PostgreSQL.", "Utwórz PV (hostPath lub NFS), potem PVC z matching storageClassName i accessModes. W Pod: volumeMounts + volumes.", "medium"},
			{5, "Ingress Controller", "Zainstaluj Ingress Controller (np. nginx-ingress). Skonfiguruj Ingress z routingiem do dwóch różnych serwisów.", "helm install ingress-nginx ingress-nginx/ingress-nginx. Ingress: rules z host i paths kierującymi do różnych services.", "hard"},
			{6, "Helm Chart", "Stwórz własny Helm Chart dla aplikacji. Użyj templates, values.yaml i helpers. Wdróż chart na klaster.", "helm create myapp. Edytuj templates/deployment.yaml, values.yaml. Zainstaluj: helm install myrelease ./myapp.", "hard"},
			{7, "RBAC i Network Policies", "Skonfiguruj Role-Based Access Control - utwórz ServiceAccount, Role i RoleBinding. Dodaj NetworkPolicy ograniczającą ruch.", "Utwórz Role z rules (apiGroups, resources, verbs). Zbinduj do ServiceAccount przez RoleBinding. NetworkPolicy: podSelector + ingress/egress.", "hard"},
		},
	},
}

func main() {
	tmpl := template.Must(template.ParseFS(templatesFS, "templates/*.html"))

	http.Handle("/static/", http.FileServer(http.FS(staticFS)))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		tmpl.ExecuteTemplate(w, "index.html", categories)
	})

	http.HandleFunc("/category/", func(w http.ResponseWriter, r *http.Request) {
		slug := r.URL.Path[len("/category/"):]
		for _, cat := range categories {
			if cat.Slug == slug {
				tmpl.ExecuteTemplate(w, "category.html", cat)
				return
			}
		}
		http.NotFound(w, r)
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("DevOps Junior Lab running on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
