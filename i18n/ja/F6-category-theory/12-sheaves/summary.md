---
title: 概要
---

- 空間 $X$ 上のプレシーフは、セクション $F(U)$ と制限マップ $s \mapsto s|_V$ (@def:shv-presheaf) を備えた、開集合のカテゴリ $\mathsf{Open}(X)$ の反対側にある関手です。
- 束は、各カバー (@def:shv-sheaf) の局所性と接着を備えたプレシーフです。つまり、各カバー (@thm:shv-equalizer) のイコライザーを備えています。連続マップ、微分可能な関数、およびマップのセクションは層 (@prop:shv-continuous) を形成します。有界関数と定数はそうではなく、空ではない開集合が接続されている場合 (@prop:shv-constant-connected)、定数 presheaf は正確に sheaf になります。
- 離散空間上の層は集合の族 (@prop:shv-discrete) であり、シェルピンスキー空間上の層は集合のマップ (@prop:shv-sierpinski) です。有限空間上のシーブは、最小の開集合 $U_x$ (@prop:shv-finite) の値によって固定されます。
- ストーク $F_x$ は、$x$ の周りの開いたセットに対するセット $F(U)$ のフィルタリングされた極限であり、その要素はジャーム (@def:shv-stalk) です。束の中では胚芽がセクションを決定し（@prop:shv-germs-equal）、束の射は茎上の射（@thm:shv-stalks-iso）と全く同型です。
- エタレ空間 $\operatorname{Et}(F)$ は $X$ (@def:shv-etale) 上の局所準同型写像であり、層は局所準同型写像 (@thm:shv-etale-equivalence) と等価です。定数層 $\underline{A}$ は局所定数関数 (@def:shv-constant) で構成され、円上の螺旋は定数ではない局所定数層を与えます。
- 層化 $F^{\#}$ は、$\operatorname{Et}(F)$ の連続セクションで構成され、茎を保持し、層を反射サブカテゴリ (@thm:shv-sheafification) にします。 $P_A$ を $\underline{A}$ (@prop:shv-constant) に変換します。
- アーベル群の層は、セクションごとのカーネルと層化されたコーカーネル (@thm:shv-abelian) を含むアーベル カテゴリを形成します。指数関数はグローバル セクション (@prop:shv-exponential) ではなく、ストーク上にあります。
- 連続マップ $f$ は、直接イメージ $f_\ast$ と逆イメージ $f^{-1}$ (@def:shv-images)、および $f^{-1} \dashv f_\ast$ (@thm:shv-image-adjunction) を与えます。グローバル セクション、コンスタント シーブ、ストーク、超高層ビル シーブがインスタンスです。
- パッケージ `sheaf` は、すべてのカバー (@alg:shv-check) で層の状態をチェックし、有限空間 (@alg:shv-sheafify) で層を形成します。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\mathsf{Open}(X)$ | $U$ が $V$ に含まれる場合、$U$ から $V$ までの射を 1 つ持つ、空間 $X$ の開集合の圏。 @sec:shv-presheaves |
| $s\vert_V$ |プレシーフのセクション $s$ の開集合 $V$ への制限 | |
| $\mathsf{PSh}(X)$ |空間上の集合のプレシーブのカテゴリ $X$ | |
| $\mathsf{Sh}(X)$ |空間上の集合の層のカテゴリ $X$ | |
| $F_x$ |点 $x$ におけるプレシーフ $F$ のストーク、$x$ を含む開集合 $U$ 上の集合 $F(U)$ の限界。 @sec:shv-stalks |
| $[s]_x$ |プレシーフのセクション $s$ の点 $x$ の胚芽 | |
| $\operatorname{Et}(F)$ |プレシーフ $F$ のエタレ空間、そのセクションからのトポロジーとその茎の素結合。 |
| $F^{\#}$ |プレシーフの層化 $F$ | |
| $\underline{A}$ |値 $A$ を持つ定数層、ローカル定数関数は $A$ | |
| $x_\ast A$ |値 $A$ を持つ点 $x$ の超高層ビル層|
| $f_\ast F$ | $V$ 上のセクション $F(f^{-1}(V))$ を持つ、連続マップ $f$ に沿った層 $F$ の直接画像。 @sec:shv-images |
| $f^{-1} G$ |連続マップ $f$ に沿った束 $G$ の逆画像 | |
