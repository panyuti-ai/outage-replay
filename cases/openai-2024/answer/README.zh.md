# 到底發生什麼事，還有一種解法

自己試過再看。OpenAI 自己寫的報告：https://status.openai.com/incidents/ctrsv3lwd797

## 發生什麼事

一個新的監控工具上到每一台機器。每一份都一直去問 K8s 的總機（API server）要一大張清單，總機就被淹沒了。DNS（幫你查「商店在哪個地址」的電話簿）要靠總機，所以大家找不到彼此。舊的地址還留在快取裡，把問題藏了大約 20 分鐘，這段時間改動還在繼續上。而總機倒了，工程師也就沒辦法透過它把改動收回來。

## 先救回來

1. `./oncall status` 說卡在「找不到商店的地址」。商店本身是好的。
2. `kubectl` 沒回應，所以現在還不能用它刪東西。
3. 到每台機器上，把問題擋在門口：

       for w in oncall-worker oncall-worker2 oncall-worker3; do
         docker exec $w iptables -I FORWARD -p tcp --dport 6443 -j DROP
       done

4. 等 `kubectl` 有回應：`kubectl delete -f cases/openai-2024/change.yaml`
5. 把封鎖拿掉：同一個迴圈，`-I` 換成 `-D`。再跑 `./oncall done`。

OpenAI 當時三件事一起做：把叢集縮小、擋住通往總機的網路、把總機加大。第 3 步就是中間那一件。

## 讓它不再發生

商店根本不需要總機，它需要的是 DNS，而 DNS 剛好住在被淹沒的那一台：

    kubectl -n kube-system patch deployment coredns --patch-file cases/openai-2024/answer/dns.yaml

再跑 `./oncall prove`。總機還是會倒，但沒有客人發現。

`limit.yaml` 是另一條路：只給監控工具一點點額度，總機從頭到尾都不會倒。看起來更好，直到你打開那個檔案：裡面寫死了那個工具的名字。出事之前，沒有人知道會是它。限額擋得住你想得到的工具，把 DNS 搬開連你沒想到的也擋得住。兩個都試，再決定你會用哪個，把理由寫進報告。

## 這招沒解決的事

開新服務、搬家、換地址還是要靠總機。DNS 安全了，商店只是靠「已經知道的事」繼續開。完整的做法還要慢慢上線，跟大門卡住時的備用入口，這些就是 OpenAI 承諾要做的。
