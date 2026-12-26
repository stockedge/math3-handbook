---
title: 概要
---

- 空ではないセットのセット $\mathcal{F}$ に対する選択関数は、各 $X \in \mathcal{F}$ (@def:cho-choice-function) に対して $f(X) \in X$ を選択します。 ZF では、選択公理は空でない集合の空でない積、各全射の右逆行列、および各素族の横断 (@prop:cho-forms) と等価です。
- 選択により、各セットは適切な順序 (@thm:cho-well-ordering) になります。証明では、残ったものに選択関数を適用する超有限再帰によって集合がリストされ、ハートグスの定理によってそれが停止されます。したがって、各セットには基数 (@cor:cho-cardinal) があります。
- チェーンは、注文が合計されるサブセット (@def:cho-chain) です。ゾーンの補題: 半順序の各チェーンに上限がある場合、最大要素 (@thm:cho-zorn) が存在します。証明は厳密な上限を超えてハートグスの定理で止まります。有限のポーズセットの場合、@alg:cho-maximal-chain は選択の余地なく最大のチェーンを見つけます。
- 任意の 2 つのセットを比較すると、順序が正しい (@prop:cho-comparability) ことがわかります。選択、整序定理、ゾーンの補題、および比較可能性は、ZF (@thm:cho-equivalence) と同等です。
- 各半順序には線形拡張 (@thm:cho-szpilrajn) があります。 @alg:cho-linear-extension は、有限のポーズセット用に 1 つを構築します。ファミリは、その有限のサブセットが (@def:cho-finite-character) であるとき、セットがその中に含まれるとき、有限の性質を持ちます。 Tukey の補題と Hausdorff の最大原理は Zorn の補題 (@prop:cho-tukey、@prop:cho-hausdorff) に従い、ベクトル空間の最大独立集合と基底を与えます。
- 可算選択と従属選択は弱い公理 (@def:cho-countable-choice、@def:cho-dependent-choice) です。可算選択は、可算集合の可算和集合が可算であることを証明します (@prop:cho-countable-union)。従属選択は、無限降順シーケンスのない関係が十分に根拠があることを証明します (@prop:cho-descending)。
- ZF が一貫している限り、ZF は選択を証明することも反駁することもありません (Gödel、Cohen)。選択により、ボールを有限個の部分に切断して 2 つのボール (バナッハとタルスキー) を作ることができます。
- Mathlib では、選択はロジックの公理 `Classical.choice` であり、`zorn_le`、`zorn_subset`、`WellOrderingRel`、`Function.Embedding.total`、`extend_partialOrder` はこの章の結果を述べています。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\mathsf{CC}$ |可算選択の公理 | @sec:cho-weak-forms |
| $\mathsf{DC}$ |依存的な選択の公理 | @sec:cho-weak-forms |
