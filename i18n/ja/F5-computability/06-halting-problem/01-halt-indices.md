---
title: 数字としてのプログラム
---

第 1 章では、すべてのレジスタ プログラムに番号を付け、すべての番号をプログラムに割り当てました: $\#\mathrm{halt} = 0$、$\#\mathrm{inc}(r) = 2r + 1$、$\#\mathrm{dec}(r, k) = 2\pi(r, k) + 2$、そしてプログラム $I_1, \dots, I_n$ は $\operatorname{code}(\# I_1, \dots, \# I_n)$ (@prop:rgm-numbering) になります。このセクションでは、ボリュームの残りの部分で使用される番号付けの部分に名前を付けます。

::: definition def:halt-index (インデックス、ドメイン)
$f \colon \mathbb{N}^k \rightharpoonup \mathbb{N}$ を計算可能とします。 $e$ と $\varphi^{(k)}_e = f$ は、$f$ の **インデックス** です。 $\varphi_e$のドメインは
$$ W_e = \{ x \in \mathbb{N} : \varphi_e(x) \downarrow \}, $$
$P_e$ が停止する入力のセット。
:::

::: lean def:halt-index
:::

@fig:halt-numbering には、最初の 20 個のプログラムがリストされます。それらのほとんどはすぐに止まります。 $P_2$ は $\mathrm{inc}(0)$ であり、定数 $1$ を計算するため、$W_2 = \mathbb{N}$ になります。さらに、$P_{22} = \mathrm{dec}(0, 1)$ はすべての入力でループするため、$W_{22} = \emptyset$ になります。 $P_{56} = \mathrm{dec}(1, 1)$ は、$x = 0$ のときに正確にループするため、$W_{56} = \{ x : x \ge 1 \}$、$P_{3566} = \mathrm{dec}(1, 0), \mathrm{dec}(0, 2)$ は $0$、つまり $W_{3566} = \{ 0 \}$ でのみ停止します。数値はプログラムの長さに応じて急速に増加します。第 1 章のプログラム Add には 7 つの命令と、$99$ 桁の数値が含まれています。

::: figure fig:halt-numbering {fig=f5-halt-numbering width=1.0}
それぞれが計算する 1 つの引数の関数を使用して、番号順に $P_0, \dots, P_{19}$ をプログラムします。プログラムは$\mathrm{halt}$またはプログラムにない命令番号に達すると停止しますので、$\mathrm{dec}(0, 0)$は$R_0 = 0$で一気に停止します。
:::

番号付けに関する 2 つの事実がこの章を担っています。マップ $e \mapsto P_e$ と $P \mapsto$ の数は、第 1 章の関数 `ProgramOf` と `ProgramCode` のアルゴリズムによって計算されます。そして、計算可能な関数はすべてリストに無限に出現します。

::: proposition prop:halt-padding (パディング補題)
すべての $e$ および $k$ に対して、$\varphi^{(k)}_{\operatorname{pad}(e)} = \varphi^{(k)}_e$ および $\operatorname{pad}(e) > e$ を含む基本再帰関数 $\operatorname{pad}$ があります。したがって、すべての計算可能な関数には、無限に多くのインデックス ($e < \operatorname{pad}(e) < \operatorname{pad}(\operatorname{pad}(e)) < \cdots$) があります。
:::

::: proof
$\operatorname{pad}(e)$ を、$P_e$ の後に 1 つの $\mathrm{halt}$ が続く数とします。 $P_e$ に $n$ 命令がある場合、新しいプログラムには $n + 1$ 命令として $\mathrm{halt}$ が含まれます。 $P_e$ の実行は、$\mathrm{halt}$ または $1, \dots, n$ 以外の命令番号で停止し、命令 $n + 1$ は $\mathrm{halt}$ であるため、新しいプログラムもこれらのそれぞれで停止します。したがって、実行はステップごとに一致します。

コード上では、$\operatorname{pad}$ は、$e = 1 + \pi(a_1, 1 + \pi(a_2, \dots 1 + \pi(a_n, 0)))$ の最も内側の $0$ を $\operatorname{code}(0) = 1$ に置き換えます。 $\pi(m, n)$ は $n$ と増加するため、ネストの各レベルが増加し、$\operatorname{pad}(e) > e$ になります。この関数は、@prop:prec-coding による基本的な帰納的です。$e$ をデコードし、$0$ を追加して、再びコード化し、$e$ の長さによって制限されたループを使用します。
:::

::: lean prop:halt-padding
:::

第 1 章では、@exr:rgm-padding で無限に多くのインデックスを要求しました。 **パディング補題** は、原始的な再帰関数がそれらを生成し、それが増加することを追加します。第 8 章では、再帰定理でこの形式を使用します。

::: check chk:halt-indices
1. @fig:halt-numbering のどのプログラムが定数 $0$ を計算し、どのプログラムが定数 $1$ を計算しますか?
2. $W_{11}$とは何ですか？ $\operatorname{pad}(2)$を計算します。
3. プログラムの先頭に $\mathrm{halt}$ を追加するとパディングが行われないのはなぜですか?
:::
