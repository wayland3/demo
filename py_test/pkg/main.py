import asyncio
import random
import time

async def call_api(task_id: int) -> str:
    """模拟一个不稳定的 API：随机耗时、随机失败。不要改这个函数。"""
    delay = random.uniform(0.5, 3)
    await asyncio.sleep(delay)
    if random.random() < 0.2:
        raise ConnectionError(f"API {task_id} failed")
    return f"API {task_id} ok ({delay:.1f}s)"

class Fetch():
    MAX_RETRIES=3
    TIMEOUT = 2
    CONCURRENCY = 5                      # 最多同时跑 5 个

    def __init__(self):
        self._sem = asyncio.Semaphore(Fetch.CONCURRENCY)

    async def fetch(self,id :int) ->str|None:
        for _ in range(Fetch.MAX_RETRIES):
            try:
                async with self._sem, asyncio.timeout(Fetch.TIMEOUT):
                    return await call_api(id)
            except:
                continue
        return None


async def main():
    # 你的调度逻辑从这开始
    fetcher=Fetch()
    l= [fetcher.fetch(i) for i in range(1, 11)]
    result = await asyncio.gather(*l)
    print(result)

asyncio.run(main())