package funcs

import "context"

func getMilestoneProgram(ctx context.Context, client client, s *VarStore) error {
	_, _, err := client.HeadlessAPI.GetMilestoneProgram(ctx).Execute()
	return err
}
