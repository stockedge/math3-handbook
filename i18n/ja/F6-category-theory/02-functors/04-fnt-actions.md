---
title: ファンクターとしてのグループアクション
---

小さなカテゴリの関手は、別のカテゴリに描かれたそのカテゴリの図です。小カテゴリがグループの場合、絵は集団行動となる。ポーズセットの場合、写真は一連のセットの間にマップが配置されたものになります。このセクションでは、両方を関手として読み取ります。

## アクション

$G$ をグループ、$\mathsf{B}G$ をそのカテゴリとし、1 つのオブジェクト $\ast$ (@ex:cat-monoid-category) とします。関手 $F \colon \mathsf{B}G \to \mathsf{Set}$ はセット $X = F(\ast)$ を与え、$g \in G$ ごとにマップ $F(g) \colon X \to X$ を与えます。

::: proposition prop:fnt-actions (アクションはファンクターです)
$G$ をグループとします。関手 $F \colon \mathsf{B}G \to \mathsf{Set}$ は、セット $X = F(\ast)$ (A3、@def:act-action) 上の $G$ のアクションと同じです。アクションは $g \cdot x = F(g)(x)$、関手は $F(g) = (x \mapsto g \cdot x)$ です。
:::

::: proof
関手の法則は $F(1) = 1_X$ と $F(gh) = F(g) \circ F(h)$ です。 $x$ に適用すると、アクションの 2 つの公理である $1 \cdot x = x$ および $(gh) \cdot x = g \cdot (h \cdot x)$ となります。各 $F(g)$ は、@prop:fnt-preserves-iso による逆 $F(g^{-1})$ を含む全単射です。
:::

::: lean prop:fnt-actions
:::

@fig:fnt-action は、$S_3$ のアクションを $\{1, 2, 3\}$ にこのように描画します。関手は 1 つのオブジェクトを 3 つの点のセットに送信し、各要素をその順列に送信します。

::: figure fig:fnt-action {fig=f6-fnt-action width=0.85}
関手 $\mathsf{B}S_3 \to \mathsf{Set}$ としての 3 点に対する $S_3$ のアクション。左: 1 つのオブジェクト $\ast$ とその 6 つの射のうちの 2 つ、$s = (1\,2)$ と $t = (1\,2\,3)$。右: $\ast$、セット $\{1, 2, 3\}$ の画像。$s$ は黒で、$t$ はポイントのマップとしてアクセント カラーで描かれています。プログラムは、すべての $36$ ペアの $F(gh) = F(g) \circ F(h)$ をチェックします。
:::

同じ読み取り値が他のターゲットでも機能します。

::: example ex:fnt-actions (グループから外れたファンクター)
1. 関手 $\mathsf{B}G \to \mathsf{Vect}_K$ は、空間 $V$ と、$\rho(gh) = \rho(g)\rho(h)$ との各 $g$ に対する $V$ の線形同型写像 $\rho(g)$ を与えます。これは、$G$、準同型写像 $G \to \mathrm{GL}(V)$ の線形表現です。 $V = K^n$ の場合、それは準同型 $G \to \mathrm{GL}_n(K)$ です。
2. 関手 $\mathsf{B}G \to \mathsf{Top}$ は、$\mathbb{Z}$ が変換によって $\mathbb{R}$ に作用する場合と同様に、同相写像による空間上の $G$ の作用です。
3. 関手 $\mathsf{B}\mathbb{Z} \to \mathsf{Set}$ は、$F(n) = F(1)^n$ 以降、全単射 $F(1)$ によって固定されます。したがって、これは 1 つの全単射を含むセットです。関手 $\mathsf{B}(\mathbb{N}, +) \to \mathsf{Set}$ は、それ自体への 1 つのマップを含むセットであり、全単射である必要はありません。
4. 関手 $\mathsf{B}G \to \mathsf{B}H$ は、@ex:fnt-functors のパート 4 による準同型 $G \to H$ です。関手 $\mathsf{B}G \to \mathsf{Grp}$ は、自己同型による群 $N$ に対する $G$ のアクション、半直積 $N \rtimes G$ のデータです。
:::

## セットの図

$P$ をポーズセットとし、カテゴリとして見ます。関手 $F \colon P \to \mathsf{Set}$ は、$p \in P$ ごとにセット $F(p)$ を与え、$p \le q$ のたびにマップ $F(p) \to F(q)$ を与えます。法律では、$p \le p$ のマップがアイデンティティであり、$p \le r$ のマップは $p \le q$ と $q \le r$ のマップを合成したものであると規定されています。したがって、$F(p)$ から $F(r)$ までのマップのパスはすべて一致します。

::: example ex:fnt-diagrams (ポセットから外れたファンクター)
1. 通常の順序のポセット $\mathbb{N}$。関手 $\mathbb{N} \to \mathsf{Set}$ はセットとマップのシーケンスです
$$ X_0 \xrightarrow{f_0} X_1 \xrightarrow{f_1} X_2 \xrightarrow{f_2} \cdots , $$
$m \le n$ のマップは複合 $f_{n-1} \circ \dots \circ f_m$ でなければならないためです。一連のマップはこのように関手を与えます。
2. カテゴリ $\mathsf{2}$。関手 $\mathsf{2} \to \mathsf{Set}$ は 1 つのマップ $X_0 \to X_1$ です。
3. 空間 $X$ の開集合のポセット (包含順)。 $U$ を一連の連続関数 $U \to \mathbb{R}$ に送信し、$V \subseteq U$ を $U$ から $V$ への制限に送信するルールは、順序を逆にします。つまり、このポセットの逆から $\mathsf{Set}$ への関手になります。第 12 章では、このような関手を presheaf と呼びます。
:::

いずれの場合も、小さなカテゴリ $\mathcal{I}$ からの関手は、ターゲット内の形状 $\mathcal{I}$ の図です。第 5 章では、このような図の限界について取り上げます。

::: check chk:fnt-actions
1. 左乗算によってそれ自体に $G$ のアクションを与える関手 $\mathsf{B}G \to \mathsf{Set}$ はどれですか?活用によってそれ自体に？
2. 関手 $\mathsf{B}(\mathbb{Z}/2) \to \mathsf{Set}$ は、どのような追加構造を備えたセットですか?
3. $F \colon \mathbb{N} \to \mathsf{Set}$ に $F(n) = \{0, 1, \dots, n\}$ とその包含物をマップとして持たせます。 $2 \le 5$のマップは何ですか?
:::
