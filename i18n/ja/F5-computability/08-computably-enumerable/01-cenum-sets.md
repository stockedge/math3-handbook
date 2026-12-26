---
title: 計算可能に数えられる集合
---

セットのメンバーで停止し、他の数では永久に実行されるプログラムは、有限時間内に各メンバーを確認します。 Dovetailing は、このようなプログラムをリスト (@prop:halt-dovetail) に変換します。このセクションでは、プログラムのドメインを定義として取り上げ、他の自然な定義が同じセットを与えることを示します。

::: definition def:cenum-ce (計算可能に数えられる集合)
集合 $A \subseteq \mathbb{N}$ は **計算可能に列挙可能な集合**、または c.e.ある $e$ に対して $A = W_e$ の場合、つまり、$A$ が 1 つの引数の部分計算可能関数の定義域である場合に設定されます。 $A \subseteq \mathbb{N}^k$ のセットは c.e.です。それが $k$ 引数の部分計算可能関数のドメインである場合。
:::

::: lean def:cenum-ce
:::

古い本には、帰納的に列挙可能、または r.e. と書かれています。 F2 は、プログラムがリストできるセットに対して *listable set* という単語を使用しました。@thm:cenum-equivalent-forms は、これが同じ概念であることを示しています。定義により、$W_0, W_1, W_2, \dots$ はすべての c.e. のリストです。それぞれを何度も繰り返します。プログラム $P_e$ と $W_e = A$ は、$A$ のメンバーについては「はい」と答えますが、他のメンバーについては答えません。

すべての決定可能なセットは ce です。プログラムが指標関数 $\chi_A$ を計算する場合、答えが $0$ のときにループするように変更します。新しいプログラムは $A$ で正確に停止します。 Mathlib は c.e. を呼び出します。述語 `REPred`。

::: theorem thm:cenum-equivalent-forms (定義の 4 つの形式)
セット $A \subseteq \mathbb{N}$ の場合、以下は同等です。

1. $A$ は部分計算可能関数の領域です。
2. $A$ は、部分的に計算可能な関数の範囲です。
3. $A = \emptyset$ または $A$ は、計算可能な関数の合計の範囲です。
4. 決定可能な関係 $R \subseteq \mathbb{N}^2$ の場合は $A = \{ x : \exists y \, R(x, y) \}$。
:::

::: lean thm:cenum-equivalent-forms
:::

Form 3 は印刷マシンです。$f(0), f(1), f(2), \dots$ を印刷するプログラムは、次に $A$ のメンバーを正確に印刷します。任意の順序で何度も印刷できます。フォーム 4 には、各メンバーにプログラムがチェックできる証人 $y$ がいると記載されています。

::: proof
@fig:cenum-forms の二乗に沿って、$1 \Rightarrow 4 \Rightarrow 3 \Rightarrow 2 \Rightarrow 1$ を証明します。

($1 \Rightarrow 4$) $A = W_e$ にしましょう。 @exr:murec-graph、$x \in W_e$ はまさに $\exists s \, T(e, x, s)$ のときであり、Kleene の述語 $T$ は原始帰納 (@thm:murec-normal-form) です。 $R(x, s) = T(e, x, s)$ を取得してください。

($4 \Rightarrow 3$) $A \ne \emptyset$ にして、$a \in A$ を修正します。定義する
$$ f(z) = \begin{cases} \pi_1(z) & \text{if } R(\pi_1(z), \pi_2(z)), \\ a & \text{otherwise.} \end{cases} $$
この場合、$f$ は合計で計算可能であり、その各値は $A$ にあります。 $x \in A$ と証人 $y$ の場合は、$f(\pi(x, y)) = x$。したがって、$A$ は $f$ の範囲です。

($3 \Rightarrow 2$) 全体関数は部分関数であり、$\emptyset$ はどこにも定義されていない関数の範囲です。

($2 \Rightarrow 1$) $\varphi_e$の範囲を$A$とする。入力 $x$ では、プログラムが $z = 0, 1, 2, \dots$ を介して実行され、$z = \pi(u, t)$ に書き込みます。 $t$ ステップで $u$ 上で $P_e$ を実行し、実行が出力 $x$ で停止した場合は停止します。一部の $u$ が $\varphi_e(u) = x$ になると正確に停止するため、そのドメインは $A$ になります。
:::

::: figure fig:cenum-forms {fig=f5-cenum-forms width=0.9}
C.E. の 4 つの形式セットとそれらの間の @thm:cenum-equivalent-forms の証明。それぞれの矢印は、ある形式の説明を次の形式の説明に変える構造に名前を付けています。
:::

第 6 章で行ったように、$2 \Rightarrow 1$ の証明は $(u, t)$ のペアに当てはまります。途中でリストの順番が崩れてしまいます。 @fig:cenum-opening では、プログラム $P_{10}$ が $10$ ですぐに停止するため、$10$ が $9$ の前に来ます。無限集合を昇順に出力するプログラムはそれを決定するため (@exr:cenum-squares)、$K$ にはそのようなリストはありません。

C.E.セットは、and、or、$\exists$ および有界 $\forall$ では閉じられますが、否定または無制限 $\forall$ では閉じられません。

::: proposition prop:cenum-union (ユニオン、インターセクション、およびプリイメージの下でのクロージャ)
$A$ と $B$ が c.e. の場合、$A \cup B$ と $A \cap B$ も同様です。 $f$ が合計で計算可能で、$B$ が c.e である場合、$f^{-1}(B)$ は c.e です。特に、$A \le_m B$ および $B$ が c.e. の場合、$A$ は c.e. になります。
:::

::: proof
$A = W_a$ と $B = W_b$ とします。 $A \cap B$ の場合は、$x$ で $P_a$ を実行してから、$x$ で $P_b$ を実行します。 $A \cup B$ の場合、$x$ で $P_a$ と $P_b$ を 1 ステップずつ順番に実行し、いずれかの実行が停止したらすぐに停止します。 $f^{-1}(B)$ の場合、$f(x)$ を計算し、それに対して $P_b$ を実行します。減額は$f$(@def:rice-many-one)などです。
:::

::: lean prop:cenum-union
:::

::: proposition prop:cenum-projection (投影)
$R \subseteq \mathbb{N}^2$ が c.e. の場合、$\{ x : \exists y \, R(x, y) \}$ は c.e. になります。
:::

::: proof
$1 \Rightarrow 4$ の証明はペアのセットに対して機能するため、決定可能な $Q$ に対しては $R(x, y) \iff \exists s \, Q(x, y, s)$ となります。すると、$\exists y \, R(x, y) \iff \exists z \, Q(x, \pi_1(z), \pi_2(z))$、$x$と$z$の関係$Q(x, \pi_1(z), \pi_2(z))$が決まります。フォーム 4 が適用されます。
:::

::: lean prop:cenum-projection
:::

@sec:cenum-rice-shapiro が示すように、証人に対する検索では集合 c.e が保持されますが、反例に対するすべての $y$ に対する検索では保持されません。 @exr:murec-graph により、部分計算可能関数の定義域とグラフは次のようになります。逆に、c.e を持つ関数は、グラフは計算可能です(@exr:cenum-graph)。

::: check chk:cenum-sets
1. $e$ のセットは、$P_e$ に命令 $\mathrm{halt}$ があるようなものですか?
2. 範囲が $K$ の合計計算可能な関数を与えます。
3. $4 \Rightarrow 3$ の証明に要素 $a \in A$ が必要なのはなぜですか?
:::
