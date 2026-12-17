# Milestone

A points threshold in a Milestones program and the rewards it opens up.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** |  | 
**name** | **str** |  | 
**image_url** | **str** |  | 
**point_threshold** | **int** | Points needed in the current period to reach this milestone. | 
**rewards** | [**List[MilestoneReward]**](MilestoneReward.md) | Rewards for reaching this milestone. Rewards whose package has been removed or disabled are left out. | 

## Example

```python
from TebexHeadless.models.milestone import Milestone

# TODO update the JSON string below
json = "{}"
# create an instance of Milestone from a JSON string
milestone_instance = Milestone.from_json(json)
# print the JSON string representation of the object
print(Milestone.to_json())

# convert the object into a dict
milestone_dict = milestone_instance.to_dict()
# create an instance of Milestone from a dict
milestone_from_dict = Milestone.from_dict(milestone_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


