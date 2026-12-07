# MilestoneProgramResponse


## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**data** | [**MilestoneProgram**](MilestoneProgram.md) |  | 

## Example

```python
from TebexHeadless.models.milestone_program_response import MilestoneProgramResponse

# TODO update the JSON string below
json = "{}"
# create an instance of MilestoneProgramResponse from a JSON string
milestone_program_response_instance = MilestoneProgramResponse.from_json(json)
# print the JSON string representation of the object
print(MilestoneProgramResponse.to_json())

# convert the object into a dict
milestone_program_response_dict = milestone_program_response_instance.to_dict()
# create an instance of MilestoneProgramResponse from a dict
milestone_program_response_from_dict = MilestoneProgramResponse.from_dict(milestone_program_response_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


