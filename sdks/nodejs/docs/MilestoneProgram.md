# TebexHeadlessApi.MilestoneProgram

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **Number** |  | 
**name** | **String** |  | 
**description** | **String** |  | 
**pointTerm** | **String** | What the store calls its points, for display. | 
**baseEarningRate** | **Number** | Points earned per unit of the store&#39;s currency spent. Null only if the program has no configuration in effect yet. | 
**includeFreePackages** | **Boolean** | Whether free packages earn points. Null only if the program has no configuration in effect yet. | 
**freePackagePoints** | **Number** | Points earned for each free package when &#x60;include_free_packages&#x60; is true. Null only if the program has no configuration in effect yet. | 
**startTime** | **Date** | When the program starts. Null means it has no start date. | 
**expireTime** | **Date** | When the program ends. Null means it has no end date. | 
**status** | **String** | The program&#39;s status. Always &#x60;active&#x60; on these endpoints, which only return the active program. | 
**rollingPeriod** | **String** | How often points reset. Null for a one-off campaign that ends at the end of its month instead of rolling over. | 
**currentPeriodStart** | **Date** | Start of the current period (UTC). Points and claims count from here. This can be partway through a month if the store reset points. | 
**nextPeriodStart** | **Date** | When points next reset (UTC). Null when &#x60;rolling_period&#x60; is null. | 
**milestones** | [**[Milestone]**](Milestone.md) | The program&#39;s milestones, sorted by &#x60;point_threshold&#x60;, lowest first. Empty if the program has no configuration in effect yet. | 



## Enum: StatusEnum


* `draft` (value: `"draft"`)

* `active` (value: `"active"`)

* `stopped` (value: `"stopped"`)





## Enum: RollingPeriodEnum


* `monthly` (value: `"monthly"`)

* `annually` (value: `"annually"`)

* `null` (value: `"null"`)




