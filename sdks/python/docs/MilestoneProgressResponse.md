# MilestoneProgressResponse


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**data** | [**MilestoneProgress**](MilestoneProgress.md) |  | 

## Example

```python
from TebexHeadless.models.milestone_progress_response import MilestoneProgressResponse

# TODO update the JSON string below
json = "{}"
# create an instance of MilestoneProgressResponse from a JSON string
milestone_progress_response_instance = MilestoneProgressResponse.from_json(json)
# print the JSON string representation of the object
print(MilestoneProgressResponse.to_json())

# convert the object into a dict
milestone_progress_response_dict = milestone_progress_response_instance.to_dict()
# create an instance of MilestoneProgressResponse from a dict
milestone_progress_response_from_dict = MilestoneProgressResponse.from_dict(milestone_progress_response_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


