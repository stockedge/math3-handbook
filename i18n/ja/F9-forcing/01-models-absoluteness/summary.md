---
title: 概要
---

- 相対化 $\varphi^M$ は、$\varphi$ の各量化子を $M$ (@def:absm-relativization) で境界付けします。セットの$M$と1つの式の場合、$(M, \in)$（@lem:absm-two-readings）で満足と一致します。適切なクラスの場合、「$M$ は ZFC のモデルです」がスキーマになります。
- 理論 $T$ がクラス $N$ が空ではなく、$S$ の各公理を満たすことを証明する場合、$S$ の矛盾は $T$ (@thm:absm-relative-consistency) の矛盾を与えます。
- 推移的なクラスでは、拡張性と基礎が当てはまります。他の公理はそれぞれ、特定のセットがクラス (@prop:absm-axiom-tests) 内にあるかどうかを尋ねます。
- 通常の不可算 $\kappa$ の場合、$H(\kappa)$ はべき乗集合公理 (@thm:absm-h-kappa) のない ZFC のモデルです。 $\kappa$がアクセスできない場合（@prop:absm-h-kappa-power）、まさにZFCのモデルです。
- $\Delta_0$ 式は推移クラス (@thm:absm-delta-zero) では絶対です。 $\Sigma_1$ 式は上昇し、$\Pi_1$ 式は下降します (@cor:absm-sigma-one)。 「枢機卿である」、「数えられない」、「の累乗である」は絶対的なものではありません。
- 絶対ステップによる再帰は、べき乗集合公理 (@thm:absm-recursion) のない ZF の推移モデルでは絶対です。順位、順序数算、$V_\omega$、満足度(@prop:absm-recursive-notions)、根拠の強さ(@prop:absm-well-founded)は絶対です。
- 基礎がなければ、十分に根拠のある集合のクラス $\mathrm{WF}$ は ZF (@thm:absm-wf) のすべての公理を満たします。したがって、基礎は他の公理と比較して一貫しています。
- ZFC の定理の有限リストごとに、可算推移モデル、つまり反射、可算サブモデル、崩壊 (@thm:absm-ctm) が存在します。実数が欠落しており、その $\omega_1$ は可算です (@ex:absm-two-views、@prop:absm-height)。
- 可算 $X \preccurlyeq H(\theta)$ の場合、集合 $X \cap \omega_1$ は順序数であり、これらの順序数にはクラブ (@prop:absm-submodels) が含まれます。
- プログラムは、有限推移集合 (@alg:absm-evaluate) 内の各式を評価します。 $V_4$ には 4131 個の推移的なサブセットがあります。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\varphi^M$ |すべての量化子が $M$ で囲まれた数式 | |
| $\mathbf{V}$ |すべての集合のクラス | @sec:absm-relativization |
| $\mathbf{Ord}$ |すべての順序数のクラス | @sec:absm-relativization |
| $\ulcorner \varphi \urcorner$ |式 $\varphi$ のコード | |
| $\operatorname{TC}(x)$ | $x$ の推移閉包 | |
| $H(\kappa)$ | $\kappa$ より小さい継承基数を持つセットのセット | |
| $\mathrm{WF}$ |十分に根拠のある集合のクラス | @sec:absm-well-founded-sets |
| $\omega_1^M$ | $M$ が不可算と呼ぶ最小順順序数 | |
| $X \preccurlyeq Y$ | $X$ は、$Y$ の基本サブモデルです。 |
| $\delta_X$ |順序数 $X \cap \omega_1$ | |
