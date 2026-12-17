# MilestoneProgress

A player's progress in the current period of the store's Milestones program.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**program** | [**MilestoneProgram**](MilestoneProgram.md) |  | 
**username_id** | **str** | The platform ID of the basket&#39;s authenticated player. | 
**current_milestone** | [**Milestone**](Milestone.md) |  | 
**next_milestone** | [**Milestone**](Milestone.md) |  | 
**point_balance** | **int** | Points earned in the current period. | 
**points_to_next_milestone** | **int** | Points still needed to reach &#x60;next_milestone&#x60;. Null when &#x60;next_milestone&#x60; is null. | 
**available_rewards** | [**List[MilestoneReward]**](MilestoneReward.md) | Rewards on reached milestones that the player can still use this period. | 
**claimed_rewards** | [**List[MilestoneReward]**](MilestoneReward.md) | Rewards already used this period. An &#x60;exclusive&#x60; reward counts once bought, or while held in this basket. A &#x60;free&#x60; or &#x60;discount&#x60; reward counts once its purchase is complete. | 
**locked_rewards** | [**List[MilestoneReward]**](MilestoneReward.md) | Rewards on milestones the player has not reached. | 
**milestone_reached_at** | **datetime** | When the player reached &#x60;current_milestone&#x60; this period. Null when &#x60;current_milestone&#x60; is null, and for a player with no purchases yet this period (even if they hold a 0-point milestone). | 

## Example

```python
from TebexHeadless.models.milestone_progress import MilestoneProgress

# TODO update the JSON string below
json = "{}"
# create an instance of MilestoneProgress from a JSON string
milestone_progress_instance = MilestoneProgress.from_json(json)
# print the JSON string representation of the object
print(MilestoneProgress.to_json())

# convert the object into a dict
milestone_progress_dict = milestone_progress_instance.to_dict()
# create an instance of MilestoneProgress from a dict
milestone_progress_from_dict = MilestoneProgress.from_dict(milestone_progress_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


