Use https://markdownlivepreview.com/ for good vizualization.

## Notes
1. A cacheEntry that contains both key and value must be used for O(1) eviction. This allows for O(1) eviction by providing the key needed to delete the map entry immediately.

## Observations
1. When adding a new element to the cache, it is safer to make the list's insertion function return the created node, because if two separate steps are used to add an item and then retrieve the head, there's a risk of race condition.
```
c.list.InsertAtHead(v)
c.keyMap[k] = c.list.Head()     // risk: head might have changed in a concurrent env
```
vs
```
newNode := c.list.InsertAtHead(v) 
c.keyMap[k] = newNode           // guaranteed to be the node we just created
```
2. Similarly, design the deletion function to return the node it just removed in order to ensure atomicity in concurrent env.
```
if len(c.keyMap) >= c.capacity {
    nodeToEvict := c.list.Tail()                // risk: tail could change before the RemoveTail() line in a concurrent env
    delete(c.keyMap, nodeToEvict.data.k)
    c.list.RemoveTail()
}
```
vs
```
if len(c.keyMap) >= c.capacity {
    removedNode := c.list.RemoveTail()
    if removedNode != nil {
        delete(c.keyMap, removedNode.data.k)    // guaranteed to remove the correct key
    }
}
```

## Other resources
1. LRU cache in Go \
https://dev.to/johnscode/implement-an-lru-cache-in-go-1hbc \
https://freedium-mirror.cfd/https://medium.com/@mehul25/implementing-lru-cache-in-go-439d762c9d33
2. DLL in GO \
https://medium.com/@danielabatibabatunde1/mastering-linked-lists-in-golang-fd080a591533
