package duckdns

import (
	"context"
	"fmt"
	"strings"

	"github.com/cert-manager/cert-manager/pkg/acme/webhook/apis/acme/v1alpha1"
	"github.com/csp33/cert-manager-duckdns-webhook/src/config"
	"github.com/csp33/cert-manager-duckdns-webhook/src/helpers"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/klog/v2"
)

type connectorCreatorFunc func(token string) *Connector

type Solver struct {
	client           kubernetes.Interface
	connectorCreator connectorCreatorFunc
}

func NewSolver(client kubernetes.Interface) *Solver {
	return &Solver{
		client:           client,
		connectorCreator: NewConnector,
	}
}

func (solver *Solver) Name() string {
	return "duckdns"
}

func (solver *Solver) Initialize(kubeClientConfig *rest.Config, _ <-chan struct{}) error {
	cl, err := kubernetes.NewForConfig(kubeClientConfig)
	if err != nil {
		return err
	}
	solver.client = cl

	return nil
}

func (solver *Solver) Present(ch *v1alpha1.ChallengeRequest) error {
	connector, domain, err := solver.createDuckDNSConnector(ch)
	if err != nil {
		return err
	}

	res, err := connector.SetTXTRecord(context.Background(), domain, ch.Key)
	if err != nil {
		klog.Errorf("Failed to set TXT record: %v", err)
		return err
	}
	body, err := helpers.GetResponseBody(res)
	if err != nil {
		klog.Errorf("Failed to get response body for request %v", res)
		return err
	}
	klog.Infof("Got status %v body %v when updating TXT record with %v for %v", res.Status, body, ch.Key, ch.ResolvedFQDN)
	return checkDuckDNSAnswer(body, ch.ResolvedFQDN)
}

func (solver *Solver) CleanUp(ch *v1alpha1.ChallengeRequest) error {
	connector, domain, err := solver.createDuckDNSConnector(ch)
	if err != nil {
		return err
	}

	res, err := connector.CleanTXTRecord(context.Background(), domain)
	if err != nil {
		klog.Errorf("Failed to clean TXT record for DNS %v: %v", ch.DNSName, err)
		return err
	}
	body, err := helpers.GetResponseBody(res)
	if err != nil {
		klog.Errorf("Failed to get response body for request %v", res)
		return err
	}
	klog.Infof("Got status %v body %v when cleaning TXT record for %v", res.Status, body, ch.ResolvedFQDN)
	return checkDuckDNSAnswer(body, ch.ResolvedFQDN)
}

func (solver *Solver) createDuckDNSConnector(ch *v1alpha1.ChallengeRequest) (*Connector, string, error) {
	cfg, err := config.LoadConfig(ch.Config)
	if err != nil {
		klog.Errorf("Unable to load config: %v", err)
		return nil, "", err
	}

	token, err := config.GetDuckDNSToken(solver.client, &cfg, ch.ResourceNamespace)
	if err != nil {
		klog.Errorf("Unable to get token: %v", err)
		return nil, "", err
	}

	domain := helpers.GetDomainName(ch.DNSName)

	connector := solver.connectorCreator(*token)
	return connector, domain, nil
}

// checkDuckDNSAnswer turns a refused update into an error: DuckDNS answers HTTP 200 with "KO"
// (bad token, unknown domain), which would otherwise leave cert-manager waiting for a TXT record
// that was never set.
func checkDuckDNSAnswer(body, fqdn string) error {
	if strings.HasPrefix(body, "OK") {
		return nil
	}
	return fmt.Errorf("DuckDNS refused the TXT update for %v: %q", fqdn, body)
}
