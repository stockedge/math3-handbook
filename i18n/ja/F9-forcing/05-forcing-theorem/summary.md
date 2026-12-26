---
title: 概要
---

- $\mathbb{P}$-name は、名前と条件 (@def:fnam-name) のペア $(\sigma, p)$ のセットです。その値 $\tau_G$ は、エントリ $(\sigma, p)$ および $p \in G$ (@def:fnam-value) を含む $\sigma_G$ のセットです。
- $M[G]$ は、$M$ の名前の値のセットです。これは可算かつ推移的であり、$M$ の順序数を持ち、$M$ および $G$ (@thm:fnam-extension) を含む ZF の最も推移性の低いモデルです。
- $p \Vdash \varphi$ は、$p \in G$ (@def:fnam-forces) を含む各汎用 $G$ の $M[G]$ で $\varphi$ が true であることを意味します。関係 $\Vdash^*$ は、名前と条件 (@def:fnam-star) についてのみ話します。
- $p$ 以下の高密度の条件セットに当てはまることは、$p$ にも当てはまり、各条件には $\varphi$ (@lem:fnam-star-rules、@cor:fnam-rules) を決定する拡張機能があります。
- 強制法定理: $M[G]$ で真であることは、ある $p \in G$ (@thm:fnam-truth) によって強制法され、式ごとに関係 $\Vdash$ は $M$ (@thm:fnam-definability) で定義可能です。
- $M[G]$はZFCのモデルです。 $M[G]$ の公理の有限リストごとに、$M$ の有限リストで十分です (@thm:fnam-zfc)。密な埋め込みは拡張子を変更しません (@prop:fnam-dense-embedding)。
- 名前はアンチチェーン (@lem:fnam-mixing) の上に貼り付けることができます。したがって、強制法存在ステートメントには証人として 1 つの名前 (@lem:fnam-maximum) があり、$M[G]$ 内の $A \in M$ の各サブセットには適切な名前 (@prop:fnam-nice-names) が付けられます。
- 強制法引数は、ZFC に一貫性がある場合、$\psi$ を含む ZFC も一貫性があることを証明します。 ZFC (@thm:fnam-consistency) のモデルは必要ありません。
- $\varphi$ を強制法する条件は完了の要素 $\lVert \varphi \rVert$ を形成し、論理符号は代数の演算 (@def:fnam-boolean-value、@prop:fnam-boolean-rules) になります。
- 有限のポーズセット、有限の名前、および有限の式の場合、プログラムは値と強制法関係 (@alg:fnam-evaluate、@alg:fnam-force) を計算します。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $M^{\mathbb{P}}$ | $M$ の $\mathbb{P}$ 名のクラス | |
| $\operatorname{level}(\tau)$ |名前 $\tau$ の再帰のステップ数、順序数 | |
| $\tau_G$ |フィルタ $G$ の名前 $\tau$ の値 | |
| $M[G]$ | $G$ による $M$ の汎用拡張 | |
| $\check{x}$ | $x$ の正規名 | |
| $\dot{G}$ |汎用フィルターの名前 | @sec:fnam-names |
| $\operatorname{up}(\sigma, \tau)$、$\operatorname{op}(\sigma, \tau)$ |値のペアと順序付きペアの名前 | |
| $p \Vdash \varphi$ |条件 $p$ は $\varphi$ を強制法します。 |
| $p \Vdash^* \varphi$ |名前と条件のみを使用して $M$ で定義された関係 | |
| $\lVert \varphi \rVert$ | $\varphi$ | のブール値|
