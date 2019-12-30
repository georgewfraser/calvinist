This is a Cascades-style query planner. 

The implementation is based on the [Columbia query optimizer](http://web.cecs.pdx.edu/~len/Columbia/), and closely follows the description in [Yongwen Xu's masters thesis](https://15721.courses.cs.cmu.edu/spring2019/papers/22-optimizer1/xu-columbia-thesis1998.pdf) and the [source code](https://github.com/yongwen/columbia) of his implementation. The names of the key classes are the same, except that they follow Go naming conventions, for example `optimizeInputs` instead of `O_INPUTS`.

We also use the concept of "Single Join" and "Mark Join" introduced in [The Complete Story of Joins (in HyPer)](http://btw2017.informatik.uni-stuttgart.de/slidesandpapers/F1-10-37/paper_web.pdf).
