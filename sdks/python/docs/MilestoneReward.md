# MilestoneReward

A package reward on a milestone.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** |  | 
**milestone_id** | **int** | The milestone this reward belongs to. | 
**package_id** | **int** | The numeric ID of the rewarded package. | 
**type** | **str** | What reaching the milestone gives the player:  - &#x60;free&#x60;: the package is free, once per period. - &#x60;unlocked&#x60;: the package can only be bought once the milestone is reached. - &#x60;exclusive&#x60;: the package can only be bought once the milestone is reached, and only once per period. - &#x60;discount&#x60;: a partial discount of &#x60;discount_percentage&#x60;, once per period. Can&#39;t be set up in the control panel; only returned for older rewards. | 
**discount_percentage** | **float** | The discount on the package, as a percentage. 100 for &#x60;free&#x60;, the discount for &#x60;discount&#x60;, null for &#x60;unlocked&#x60; and &#x60;exclusive&#x60;. | 

## Example

```python
from TebexHeadless.models.milestone_reward import MilestoneReward

# TODO update the JSON string below
json = "{}"
# create an instance of MilestoneReward from a JSON string
milestone_reward_instance = MilestoneReward.from_json(json)
# print the JSON string representation of the object
print(MilestoneReward.to_json())

# convert the object into a dict
milestone_reward_dict = milestone_reward_instance.to_dict()
# create an instance of MilestoneReward from a dict
milestone_reward_from_dict = MilestoneReward.from_dict(milestone_reward_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


