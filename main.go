package main
import (
	"fmt"
	"github.com/nhatanh2709/kluster/pkg/apis/nhatanh2709.dev/v1alpha1"

	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
	klient "github.com/nhatanh2709/kluster/pkg/client/clientset/versioned"

)

func main() {
	k := v1alpha1.Kluster{}
	fmt.Println(k)
	var kubeconfig *string

	if home := homedir.HomeDir(); home != "" {
		kubeconfig = flag.String("kubeconfig", filepath.Join(home, ".kube", "config"), "(optional) absolute path to the kubeconfig file")
	} else {
		kubeconfig = flag.String("kubeconfig", "", "absolute path to the kubeconfig file")
	}
	flag.Parse()

	config, err := clientcmd.BuildConfigFromFlags("", *kubeconfig)
	if err != nil {
		log.Printf("Building config from flags failed, %s, trying to build inclusterconfig", err.Error())
		config, err = rest.InClusterConfig()
		if err != nil {
			log.Printf("error %s building inclusterconfig", err.Error())
		}
	}

	klientset, err := klient.NewForConfig(config)
	if err != nil {
		log.Printf("getting klient set %s\n", err.Error())
	}

	fmt.Printf(klientset)
}