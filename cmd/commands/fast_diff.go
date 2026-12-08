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

package command

import (
	"fmt"
	"os"

	"github.com/rook/kubectl-rook-ceph/pkg/fastdiff"
	"github.com/rook/kubectl-rook-ceph/pkg/logging"
	"github.com/spf13/cobra"
)

// FastDiffCmd manages the RBD image features that ceph-csi needs for DiffIterate.
var FastDiffCmd = &cobra.Command{
	Use:   "fast-diff",
	Short: "Enable exclusive-lock, object-map and fast-diff on RBD PVC images",
	Args:  cobra.NoArgs,
}

var fastDiffListCmd = &cobra.Command{
	Use:     "ls",
	Short:   "List RBD PVCs whose image is missing exclusive-lock, object-map or fast-diff",
	Example: "kubectl rook-ceph fast-diff ls --pvc-namespace app1 -o json",
	Args:    cobra.NoArgs,
	PreRun: func(cmd *cobra.Command, args []string) {
		verifyOperatorPodIsRunning(cmd.Context(), clientSets)
	},
	Run: func(cmd *cobra.Command, args []string) {
		pool, _ := cmd.Flags().GetString("pool")
		radosNS, _ := cmd.Flags().GetString("rados-namespace")
		pvcNS, _ := cmd.Flags().GetString("pvc-namespace")
		output, _ := cmd.Flags().GetString("output")
		if output != "table" && output != "json" {
			logging.Fatal(fmt.Errorf("invalid output format %q, expected table or json", output))
		}

		images, err := fastdiff.NewManager(clientSets, operatorNamespace, cephClusterNamespace).List(cmd.Context(), fastdiff.ListOptions{
			Pool:           pool,
			RadosNamespace: radosNS,
			PVCNamespace:   pvcNS,
		})
		if err != nil {
			logging.Fatal(err)
		}
		if output == "json" {
			err = fastdiff.PrintJSON(os.Stdout, images)
		} else {
			err = fastdiff.PrintTable(os.Stdout, images)
		}
		if err != nil {
			logging.Fatal(err)
		}
	},
}

var fastDiffEnableCmd = &cobra.Command{
	Use:   "enable <pvc-namespace>/<pvc> [...] | --all",
	Short: "Enable exclusive-lock, object-map and fast-diff on RBD images that are not in use",
	Long: `Enable exclusive-lock, object-map and fast-diff on the RBD images of the given PVCs
and rebuild their object-maps. Images that are mounted, attached, mapped or are
mirrored secondaries are skipped with a reason. Re-running is safe.`,
	Example: "kubectl rook-ceph fast-diff enable app2/logs --dry-run",
	PreRun: func(cmd *cobra.Command, args []string) {
		verifyOperatorPodIsRunning(cmd.Context(), clientSets)
	},
	Run: func(cmd *cobra.Command, args []string) {
		all, _ := cmd.Flags().GetBool("all")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if all && len(args) > 0 {
			logging.Fatal(fmt.Errorf("--all cannot be combined with explicit PVCs"))
		}

		results, err := fastdiff.NewManager(clientSets, operatorNamespace, cephClusterNamespace).Enable(cmd.Context(), fastdiff.EnableOptions{
			PVCs:   args,
			All:    all,
			DryRun: dryRun,
		})
		if err != nil {
			logging.Fatal(err)
		}
		failed := 0
		for _, r := range results {
			if r.Err != nil {
				failed++
			}
		}
		if failed > 0 {
			logging.Fatal(fmt.Errorf("%d of %d images failed", failed, len(results)))
		}
	},
}

func init() {
	FastDiffCmd.AddCommand(fastDiffListCmd)
	FastDiffCmd.AddCommand(fastDiffEnableCmd)

	fastDiffListCmd.Flags().String("pool", "", "Only list images in this pool")
	fastDiffListCmd.Flags().String("rados-namespace", "", "Only list images in this RADOS namespace")
	fastDiffListCmd.Flags().String("pvc-namespace", "", "Only list PVCs in this namespace")
	fastDiffListCmd.Flags().StringP("output", "o", "table", "Output format: table|json")

	fastDiffEnableCmd.Flags().Bool("all", false, "Process every RBD PVC that is missing features")
	fastDiffEnableCmd.Flags().Bool("dry-run", false, "Run the checks and print what would be done without changing anything")
}
