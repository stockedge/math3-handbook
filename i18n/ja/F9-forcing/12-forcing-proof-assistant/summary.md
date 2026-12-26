---
title: 概要
---

- 証明アシスタントは型と用語を知っています。 CH を独立させるには、式、導出、理論 ZFC をデータとして定義し、型からモデルを構築する必要があります。
- セットはインデックス タイプを持つツリーにすることができ、2 つのツリーをセットとして同等にすることができます (@def:fpax-pset)。宇宙はアクセスできない枢機卿の役割を果たします。
- 「独立」は、$\varphi$ の導出も、$\neg \varphi$ (@def:fpax-independence-statement) の導出も存在しないと述べています。
- ブール値モデルでは、各式の値は $\mathbb{B}$ (@def:fpax-boolean-valued-model) になります。平等の法則が成立し (@prop:fpax-bvm-equality)、有限代数を計算できます (@alg:fpax-values)。条件 $p$ は、$e(p)$ が値 (@prop:fpax-forcing-values) より小さい場合に、正確に $\varphi$ を強制法します。
- 導出では値の下限 (@thm:fpax-boolean-soundness) が維持され、ZFC の各公理は値 $1$ (@thm:fpax-bvm-zfc) を持ちます。したがって、$1$ 以外の値は、ZFC が一貫している場合 (@cor:fpax-independence)、ZFC が文を証明していないことを示します。
- ccc を使用した代数では、値 $1$ (@prop:fpax-cardinals) を持つすべての基数が保持されます。 $2^{\omega_2 \times \omega}$ の通常の開代数は、CH に値 $0$ (@thm:fpax-cohen) を与えます。
- Lean 3 の証明ではブール値が使用されます。 Isabelle/ZF のものは、可算推移モデルと 22 の置換インスタンスを使用します。
- 2026 年 12 月 25 日、$\mathbf{L}$ の GCH、イーストンの定理、マーティンの公理モデル、またはスコットの定理の機械証明は見つかりませんでした。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\mathcal{U}$ |型の世界 | @sec:fpax-sets |
| $(x_i)_{i : \alpha}$ |インデックス タイプ $\alpha$ とブランチ $x_i$ を持つツリー | |
| $\Gamma \vdash \varphi$ | $\Gamma$ からの $\varphi$ の派生があります | |
| $x \Rightarrow y$ |ブール代数の要素 $\neg x \vee y$ | |
| $\mathbf{V}^{\mathbb{B}}$ |すべての $\mathbb{B}$ 名のクラス | |
| $\lVert \varphi \rVert$ |ブール値モデルの $\varphi$ の値 | |
| $\sigma^e$ | $\mathbb{P}$ 名 $\sigma$ の $\mathbb{B}$ 名 | |
| $\check{x}$ | $\mathbb{B}$ セットの名前 $x$ | |
| $U_{\alpha, n}$ |行 $\alpha$ と列 $n$ に $1$ があるテーブルのセット | |
