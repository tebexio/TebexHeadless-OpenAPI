# # MilestoneProgress

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**program** | [**\TebexHeadless\Model\MilestoneProgram**](MilestoneProgram.md) |  |
**username_id** | **string** | The platform ID of the basket&#39;s authenticated player. |
**current_milestone** | [**\TebexHeadless\Model\Milestone**](Milestone.md) |  |
**next_milestone** | [**\TebexHeadless\Model\Milestone**](Milestone.md) |  |
**point_balance** | **int** | Points earned in the current period. |
**points_to_next_milestone** | **int** | Points still needed to reach &#x60;next_milestone&#x60;. Null when &#x60;next_milestone&#x60; is null. |
**available_rewards** | [**\TebexHeadless\Model\MilestoneReward[]**](MilestoneReward.md) | Rewards on reached milestones that the player can still use this period. |
**claimed_rewards** | [**\TebexHeadless\Model\MilestoneReward[]**](MilestoneReward.md) | Rewards already used this period. An &#x60;exclusive&#x60; reward counts once bought, or while held in this basket. A &#x60;free&#x60; or &#x60;discount&#x60; reward counts once its purchase is complete. |
**locked_rewards** | [**\TebexHeadless\Model\MilestoneReward[]**](MilestoneReward.md) | Rewards on milestones the player has not reached. |
**milestone_reached_at** | **\DateTime** | When the player reached &#x60;current_milestone&#x60; this period. Null when &#x60;current_milestone&#x60; is null, and for a player with no purchases yet this period (even if they hold a 0-point milestone). |

[[Back to Model list]](../../README.md#models) [[Back to API list]](../../README.md#endpoints) [[Back to README]](../../README.md)
