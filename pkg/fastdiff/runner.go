/*
Copyright 2026 The Rook Authors. All rights reserved.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package fastdiff

import (
	"context"
	"os"

	"github.com/rook/kubectl-rook-ceph/pkg/exec"
	"github.com/rook/kubectl-rook-ceph/pkg/k8sutil"
)

// OperatorPodRunner runs rbd commands in the rook operator pod.
type OperatorPodRunner struct {
	Clientsets       *k8sutil.Clientsets
	OperatorNS       string
	ClusterNamespace string
}

// Rbd implements Runner.
func (r OperatorPodRunner) Rbd(ctx context.Context, args ...string) (string, error) {
	return exec.RunCommandInOperatorPod(ctx, r.Clientsets, "rbd", args, r.OperatorNS, r.ClusterNamespace, true)
}

// NewManager returns a Manager that runs rbd in the operator pod.
func NewManager(clientsets *k8sutil.Clientsets, operatorNamespace, clusterNamespace string) *Manager {
	return &Manager{
		Kube:   clientsets.Kube,
		Runner: OperatorPodRunner{Clientsets: clientsets, OperatorNS: operatorNamespace, ClusterNamespace: clusterNamespace},
		Out:    os.Stdout,
	}
}
