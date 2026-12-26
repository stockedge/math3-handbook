---
title: 概要
---

- ZFC は、連続体関数に関する 2 つの法則、$2^\kappa$ は減少しない、および $\operatorname{cf}(2^\kappa) > \kappa$ (@prop:east-laws) を証明します。
- GCH のモデルでは、$\kappa$ が通常の場合、$\operatorname{Fn}(\lambda \times \kappa, 2, \kappa)$ は $2^\kappa = \lambda$ を与え、$\operatorname{cf}(\lambda) > \kappa$ を与えます。他の値は、2 つの法律で許可される最小値 (@thm:east-one) です。
- 新しいモデルのポーズセットには新しい条件 (@prop:east-order) が含まれているため、2 つのステップを間違った順序で行うと基数が削除される可能性があります。地上モデルからの両方のポーズセットでは、順序は重要ではありません。
- Easton の補題: $\mathbb{P}$ に $\lambda^+$ 連鎖条件があり、$\mathbb{Q}$ が $M$ で $\lambda^+$ で閉じられているとします。次に、$\mathbb{P}$ は $\mathbb{Q}$ 以降もチェーン条件を維持し、$\mathbb{Q}$ は $\mathbb{P}$ (@lem:east-easton) 以降の順序数に $\lambda$ からの関数を追加しません。
- Easton プロダクトには、$E$ のドメイン内の各基数に対して 1 つの座標があり、そのサポートはアクセスできない各基数 (@def:east-product) の下に制限されています。通常の $\lambda$ ごとに、$\lambda^+$ 連鎖状態の部分と $\lambda^+$ で閉じた部分 (@lem:east-split) に切断できます。
- イーストンの定理: GCH のモデル上で、セットである各イーストン関数 $E$ は、同じ基数と $2^\kappa = E(\kappa)$ (@thm:east-easton) をもつモデルを与えます。この定理は定義可能なクラス (@thm:east-class) にも当てはまりますが、条件の各クラスが ZFC の公理を保持するわけではありません。
- これらのモデルでは、特異値 $\kappa$ の $2^\kappa$ は $2^{<\kappa}$ またはその後継 (@prop:east-singular) であり、特異基数仮説は真です (@prop:east-sch-models)。
- シルバーの定理: 不可算の共終性の特異基数は、GCH が失敗する最初の基数ではありません (@thm:east-silver)。 $\aleph_\omega$ の場合、特定の大きな基数が一貫している場合、これは異なる可能性があります。
- SCH では、通常の基数の値 $2^\kappa$ によってすべてのパワー $\kappa^\lambda$ (@prop:east-powers) が決定されます。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $2^{<\kappa}$ |枢機卿の $2^\mu$ の最高値 $\mu < \kappa$ | |
| $E$ |イーストン関数 | @sec:east-product |
| $\mathbb{P}_E$ | $E$ 用 Easton 製品 | |
| $\mathbb{P}_E^{\le \lambda}$、$\mathbb{P}_E^{> \lambda}$ | $\lambda$ の $\mathbb{P}_E$ の下部と上部 | |
| $G^{\le \lambda}$ | $\mathbb{P}_E^{\le \lambda}$ の汎用フィルター $G$ の部分 | |
