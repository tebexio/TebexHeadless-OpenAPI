# TebexHeadless.Model.MilestoneProgram
A store's Milestones (loyalty) program.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **int** |  | 
**Name** | **string** |  | 
**Description** | **string** |  | 
**PointTerm** | **string** | What the store calls its points, for display. | 
**BaseEarningRate** | **decimal?** | Points earned per unit of the store&#39;s currency spent. Null only if the program has no configuration in effect yet. | 
**IncludeFreePackages** | **bool?** | Whether free packages earn points. Null only if the program has no configuration in effect yet. | 
**FreePackagePoints** | **int?** | Points earned for each free package when &#x60;include_free_packages&#x60; is true. Null only if the program has no configuration in effect yet. | 
**StartTime** | **DateTime?** | When the program starts. Null means it has no start date. | 
**ExpireTime** | **DateTime?** | When the program ends. Null means it has no end date. | 
**Status** | **string** | The program&#39;s status. Always &#x60;active&#x60; on these endpoints, which only return the active program. | 
**RollingPeriod** | **string** | How often points reset. Null for a one-off campaign that ends at the end of its month instead of rolling over. | 
**CurrentPeriodStart** | **DateTime** | Start of the current period (UTC). Points and claims count from here. This can be partway through a month if the store reset points. | 
**NextPeriodStart** | **DateTime?** | When points next reset (UTC). Null when &#x60;rolling_period&#x60; is null. | 
**Milestones** | [**List&lt;Milestone&gt;**](Milestone.md) | The program&#39;s milestones, sorted by &#x60;point_threshold&#x60;, lowest first. Empty if the program has no configuration in effect yet. | 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

