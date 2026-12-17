# MilestoneProgram

A store's Milestones (loyalty) program.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** |  | 
**name** | **str** |  | 
**description** | **str** |  | 
**point_term** | **str** | What the store calls its points, for display. | 
**base_earning_rate** | **float** | Points earned per unit of the store&#39;s currency spent. Null only if the program has no configuration in effect yet. | 
**include_free_packages** | **bool** | Whether free packages earn points. Null only if the program has no configuration in effect yet. | 
**free_package_points** | **int** | Points earned for each free package when &#x60;include_free_packages&#x60; is true. Null only if the program has no configuration in effect yet. | 
**start_time** | **datetime** | When the program starts. Null means it has no start date. | 
**expire_time** | **datetime** | When the program ends. Null means it has no end date. | 
**status** | **str** | The program&#39;s status. Always &#x60;active&#x60; on these endpoints, which only return the active program. | 
**rolling_period** | **str** | How often points reset. Null for a one-off campaign that ends at the end of its month instead of rolling over. | 
**current_period_start** | **datetime** | Start of the current period (UTC). Points and claims count from here. This can be partway through a month if the store reset points. | 
**next_period_start** | **datetime** | When points next reset (UTC). Null when &#x60;rolling_period&#x60; is null. | 
**milestones** | [**List[Milestone]**](Milestone.md) | The program&#39;s milestones, sorted by &#x60;point_threshold&#x60;, lowest first. Empty if the program has no configuration in effect yet. | 

## Example

```python
from TebexHeadless.models.milestone_program import MilestoneProgram

# TODO update the JSON string below
json = "{}"
# create an instance of MilestoneProgram from a JSON string
milestone_program_instance = MilestoneProgram.from_json(json)
# print the JSON string representation of the object
print(MilestoneProgram.to_json())

# convert the object into a dict
milestone_program_dict = milestone_program_instance.to_dict()
# create an instance of MilestoneProgram from a dict
milestone_program_from_dict = MilestoneProgram.from_dict(milestone_program_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


