---
title: 満足
---

構造は言語の記号に意味を与えますが、変数には意味を与えません。式 $x < y$ は、$(\mathbb{N}, <)$ では、$x$ および $y$ の一部の値では true になりますが、他の値では false になります。したがって、最初に変数の値を修正します。次に、命題式の値 $\overline{v}(\varphi)$ が真理の割り当て $v$ から続くように、各項の値と各式の真理値が帰納的に続きます。

## 変数の代入と項の値

::: definition def:fol-assignment (変数の割り当て)
$\mathfrak{A}$ をユニバース $A$ を持つ構造体とします。 $\mathfrak{A}$ の **変数割り当て** は、変数セットから $A$ への関数 $s$ です。変数 $x$ と要素 $a \in A$ に対して、代入 $s(x \mid a)$ は、$x$ 以外の各変数で $s$ と一致し、$x$ で値 $a$ をとる代入です。
:::

::: lean def:fol-assignment
:::

したがって、$s(x \mid a)(x) = a$、および $y \neq x$ の場合は $s(x \mid a)(y) = s(y)$ になります。割り当て $s(x \mid a)(y \mid b)$ は、最初に $x$ を変更し、次に $y$ を変更します。 $x \neq y$ の場合、2 つの変更の順​​序は関係ありません。また、$s(x \mid a)(y \mid b) = s(y \mid b)(x \mid a)$ となります。 $x = y$ の場合、2 番目の変更が勝ちます: $s(x \mid a)(x \mid b) = s(x \mid b)$。

::: proposition prop:fol-term-value (用語の価値)
$\mathfrak{A}$ を構造体、$s$ を $\mathfrak{A}$ への代入とします。用語から $A$ までの関数 $t \mapsto t^{\mathfrak{A}}[s]$ は 1 つだけあります。

1. 各変数 $x$ の $x^{\mathfrak{A}}[s] = s(x)$。
2. 各定数シンボル $c$ の $c^{\mathfrak{A}}[s] = c^{\mathfrak{A}}$。
3. 各 $n$ 項関数記号 $f$ および項 $t_1, \dots, t_n$ の $(f t_1 \cdots t_n)^{\mathfrak{A}}[s] = f^{\mathfrak{A}}(t_1^{\mathfrak{A}}[s], \dots, t_n^{\mathfrak{A}}[s])$。
:::

::: proof
3 つの句は、用語の再帰によって値を定義します。 @thm:fol-unique-readability により、各項は 3 つの形式のうちの 1 つを正確に持ち、その部分が決定されるため、@thm:plf-recursion-formulas の証明のように、再帰によって関数が 1 つだけ与えられます。
:::

::: lean prop:fol-term-value
:::

要素 $t^{\mathfrak{A}}[s]$ は、$s$ の下の $\mathfrak{A}$ の $t$ の *値* です。 $\mathfrak{N}$ の @ex:fol-term の用語 $(x + S(0)) \cdot y$ について、$s(x) = 2$ および $s(y) = 3$ では、句は $0^{\mathfrak{N}}[s] = 0$、次に $S(0)^{\mathfrak{N}}[s] = 1$、次に $(x + S(0))^{\mathfrak{N}}[s] = 3$ を与え、値は $3 \cdot 3 = 9$ になります。計算は、@fig:fol-term-tree の形成ツリーを葉から根までたどります。 @fig:fol-structure-tables の構造 $\mathfrak{A}$ では、閉じた項 $f(f(c))$ は、各割り当ての下で値 $f^{\mathfrak{A}}(f^{\mathfrak{A}}(0)) = f^{\mathfrak{A}}(1) = 2$ を持ちます。

## タルスキーの定義

::: definition def:fol-satisfaction (満足)
$\mathfrak{A}$ を $\mathcal{L}$ 構造とします。 $\mathcal{L}$ の式 $\varphi$ と $\mathfrak{A}$ の代入 $s$ の間の **満足関係** $\mathfrak{A} \models \varphi[s]$ (「$\mathfrak{A}$ は $s$ の下で $\varphi$ を満足する」と読みます) は、$\varphi$ での再帰によって定義されます。

1. $\mathfrak{A} \models \bot[s]$ は $s$ がない場合に成立します。
2. $t_1^{\mathfrak{A}}[s] = t_2^{\mathfrak{A}}[s]$の場合は$\mathfrak{A} \models (t_1 = t_2)[s]$。
3. $(t_1^{\mathfrak{A}}[s], \dots, t_n^{\mathfrak{A}}[s]) \in R^{\mathfrak{A}}$の場合は$\mathfrak{A} \models R(t_1, \dots, t_n)[s]$。
4. $\mathfrak{A} \models \psi[s]$ ではない場合は $\mathfrak{A} \models \neg \psi[s]$。
5. $\mathfrak{A} \models \psi[s]$ および $\mathfrak{A} \models \chi[s]$ の場合は $\mathfrak{A} \models (\psi \wedge \chi)[s]$、$\vee$、$\to$、および $\leftrightarrow$ の真理値表も同様です。
6. 各 $a \in A$ の $\mathfrak{A} \models \psi[s(x \mid a)]$ の場合は $\mathfrak{A} \models \forall x \, \psi[s]$。
7. 一部の $a \in A$ の場合は $\mathfrak{A} \models \psi[s(x \mid a)]$ の場合は $\mathfrak{A} \models \exists x \, \psi[s]$。
:::

::: lean def:fol-satisfaction
:::

条項 1 から 5 は @thm:plf-valuation-extension の命題規則であり、変数の代わりに原子式が使用されます。第 6 条と第 7 条は新規です。彼らは割り当てを変更します。$s$ の下で $\forall x \, \psi$ を決定するために、他の多くの割り当て ($A$ の要素ごとに 1 つ) の下で $\psi$ を決定します。したがって、再帰では、式 $\psi$ ごとに、$\psi$ を満たすすべての代入のセットを定義し、すべての代入に対して一度に定義します。この定義は、代入のセット内の値を持つ @thm:plf-recursion-formulas の意味での数式の再帰であり、@prop:fol-formula-readability によって明確に定義されます。

この定義では、F1 が使用したメタ言語の「for each」および「for some」という単語によって量化子を説明します。それはそれらをより単純なものに還元するものではありません。その点は異なります。すべての式について一度、構造内の真理が何であるかを修正するため、すべての式に関する定理を帰納法によって証明できるようになります。

::: example ex:fol-satisfaction (2 つの有限構造内の文)
@fig:fol-structure-tables の構造 $\mathfrak{A}$:

1. $\mathfrak{A} \models \forall x \, R(x, f(x))$。$(a, f^{\mathfrak{A}}(a))$ のペアは $(0, 1)$、$(1, 2)$、$(2, 3)$、および $(3, 1)$ であり、それぞれが $R^{\mathfrak{A}}$ にあるためです。
2. $\mathfrak{A} \models \exists x \, \forall y \, \neg R(y, x)$、証人 $x = 0$ あり: $R^{\mathfrak{A}}$ のテーブルの列 $0$ には $1$ がありません。
3. $\mathfrak{A} \models \forall x \, \neg (f(x) = c)$。$f^{\mathfrak{A}}$ は値 $1$、$2$、$3$、$1$ を取り、$0$ は取りません。したがって、$\mathfrak{A} \models \forall x \, \exists y \, (f(y) = x)$ は $x = 0$ で失敗します。つまり、関数 $f^{\mathfrak{A}}$ は全射的ではありません。
4. $\mathfrak{A} \models \forall x \, \forall y \, (R(x, y) \to R(y, x))$ は $x = 0$ および $y = 1$ で失敗します。

@fig:fol-digraph-structure のグラフ $\mathfrak{G}$ では、各頂点には出力エッジがあるため、$\mathfrak{G} \models \forall x \, \exists y \, E(x, y)$ になります。頂点 $d$ には入力エッジがないため、$\forall y \, \exists x \, E(x, y)$ は $\mathfrak{G}$ で失敗します。量化子の順序が重要です。
:::

@fig:fol-satisfaction-recursion は、$\forall x \, \exists y \, (x < y)$ で動作する再帰を 4 つの要素の順序で示しています。各 $\forall$ と各 $\exists$ は宇宙全体に分岐し、葉は完全な代入に基づく原子式です。

::: figure fig:fol-satisfaction-recursion {fig=f2-fol-satisfaction-recursion width=0.95}
$(\{0, 1, 2, 3\}, <)$における$\forall x \, \exists y \, (x < y)$の満足。ルートは $x$ の値 $a$ で分岐し、各ノード $\exists y$ は $y$ の値 $b$ で分岐します。リーフは、$s(x \mid a)(y \mid b)$ の下の原子式 $x < y$ (true または false) です。ノード $\exists y$ は、そのリーフの 1 つが true の場合に true になります。 $a = 3$ の場合、リーフは true ではないため、ルートは false になります。
:::

## 自由変数のみが重要です

$s$ における $\exists y \, (x < y)$ の真実は、$s(x)$ に依存し、他には何も依存しません。値 $s(y)$ は条項 7 で置き換えられ、他の変数は発生しません。これは一般的に当てはまります。

::: theorem thm:fol-coincidence (偶然の補題)
$\mathfrak{A}$ を構造体、$\varphi$ を式、および $\operatorname{FV}(\varphi)$ に一致する $s_1$ および $s_2$ の割り当てとします。次に、$\mathfrak{A} \models \varphi[s_2]$ の場合に限り、$\mathfrak{A} \models \varphi[s_1]$ になります。
:::

::: proof
まず、条件について同じ事実が必要です。$s_1$ と $s_2$ が $\operatorname{var}(t)$ で一致する場合は、$t^{\mathfrak{A}}[s_1] = t^{\mathfrak{A}}[s_2]$ になります。これに用語の帰納法 (@exr:fol-coincidence-terms) が続きます。ここで、$\varphi$ の帰納法によって、すべてのペア $s_1$、$s_2$ について一度に主張を証明します。

原子式 $R(t_1, \dots, t_n)$ の場合、セット $\operatorname{FV}(\varphi)$ には、$i$ から @lem:fol-free-variables までの $\operatorname{var}(t_i)$ が含まれます。したがって、各 $i$ に対する $t_i^{\mathfrak{A}}[s_1] = t_i^{\mathfrak{A}}[s_2]$、および条項 3 の両側は同じです。式 $t_1 = t_2$ と $\bot$ は似ています。 $\operatorname{FV}(\psi)$ と $\operatorname{FV}(\chi)$ は $\operatorname{FV}((\psi \circ \chi))$ のサブセットであるため、接続詞は帰納法仮説から導き出されます。

$\varphi = \forall x \, \psi$ とすれば、$\operatorname{FV}(\varphi) = \operatorname{FV}(\psi) \setminus \{x\}$ になります。各 $a \in A$ について、割り当て $s_1(x \mid a)$ と $s_2(x \mid a)$ は $\operatorname{FV}(\psi)$ に関して一致します。$x$ では両方とも値 $a$ を持ち、$\operatorname{FV}(\psi)$ の他の各変数では $s_1$ および $s_2$ と一致し、そこで一致します。帰納法仮説によると、$a$ ごとに、$\mathfrak{A} \models \psi[s_2(x \mid a)]$ の場合に限り、$\mathfrak{A} \models \psi[s_1(x \mid a)]$ となります。したがって、第 6 条の 2 つの条件は同じです。 $\exists x \, \psi$の場合も第7項と同様です。
:::

::: lean thm:fol-coincidence
:::

文 $\sigma$ の場合、セット $\operatorname{FV}(\sigma)$ は空であるため、すべての割り当てがそれに同意します。次に、各割り当てが $\sigma$ を満たすか、どれも満たさないかのいずれかになります。 $\mathfrak{A} \models \sigma$ と書き、各割り当てが $\sigma$ を満たす場合、$\mathfrak{A}$ の $\sigma$ は *true* であり、そうでない場合は、$\mathfrak{A}$ の $\sigma$ は false であると言います。したがって、F1 のステートメントが true または false であるように、文は構造内で true または false になります。

式 $\varphi(x_1, \dots, x_n)$ と要素 $a_1, \dots, a_n \in A$ の場合、代入 $s$ の場合は $\mathfrak{A} \models \varphi[s]$、$i$ ごとに $s(x_i) = a_i$ の場合は $\mathfrak{A} \models \varphi[a_1, \dots, a_n]$ と書きます。 @thm:fol-coincidence では、他の変数での $s$ の選択は重要ではありません。たとえば、$\mathfrak{N} \models \exists z \, (x + S(z) = y)[2, 5]$ と証人 $z = 2$、および一般に $a < b$ の場合は正確に $\mathfrak{N} \models \exists z \, (x + S(z) = y)[a, b]$ になります。この式では、$+$ と $S$ のみの順序を定義します。第 9 章では、このように公式が定義する集合について検討します。

## プログラムごとの満足度

有限構造の場合、定義はアルゴリズムです。各節では、より小さな数式に関する有限多くの質問があり、節 6 と 7 では各要素が順番に試行されます。

::: algorithm alg:fol-eval (有限構造における満足)
入力: ユニバース $\{0, 1, \dots, n - 1\}$ を含む有限構造 $\mathfrak{A}$、式 $\varphi$、および $\varphi$ の変数への代入 $s$。出力: $\mathfrak{A} \models \varphi[s]$ かどうか。

1. $\varphi$ がアトミックの場合、@prop:fol-term-value によってその項の値を計算し、節 2 または 3 をテストします。 $\bot$ は false を返します
2. $\varphi$ が $\neg \psi$ または $(\psi \circ \chi)$ の場合、$s$ の下で $\psi$ と $\chi$ を評価し、接続詞の真理値表を適用します。
3. $\varphi$ が $\exists x \, \psi$ の場合: $a = 0, 1, \dots, n - 1$ の場合、$s(x \mid a)$ の下で $\psi$ を評価し、true を返した最初の $a$ で true を返します。何もない場合は false を返す
4. $\varphi$ が $\forall x \, \psi$ の場合: $a = 0, 1, \dots, n - 1$ の場合、$s(x \mid a)$ で $\psi$ を評価し、false を返す最初の $a$ で false を返します。何もない場合は true を返す
:::

$k$ 量化子の下にある $\varphi$ の部分式は、これらの $k$ 変数の値の選択ごとに 1 回、最大 $n^k$ 回評価されます。したがって、アルゴリズムは最大で $|\varphi| \cdot n^{\operatorname{qd}(\varphi)}$ 部分式を評価します。ここで、$|\varphi|$ は $\varphi$ の長さです。量化子の深さが増すにつれてコストは急速に増加します。$100$ 要素を持つ構造上に 4 つのネストされた量化子を含む文には、最大 $10^8$ ステップが必要です。 example/F2/fol の関数 `Sat` がアルゴリズムを実行します。量化子の部分は、マップ `s` をその場で変更し、最後に古い値を復元します。

```go file=examples/F2/fol/eval.go region=eval
want := f.Kind == Ex // ∃ looks for an element that satisfies the body, ∀ for one that does not
old, had := s[f.Var]
found := false
for a := 0; a < m.N && !found; a++ {
    s[f.Var] = a // the assignment s(x | a)
    found = m.Sat(f.A, s) == want
}
if had {
    s[f.Var] = old
} else {
    delete(s, f.Var)
}
return found == want
```

テストは @ex:fol-satisfaction の文章をチェックします。 $\mathbb{Z}_5$ では、$2$ は $5$ を法とする平方ではないため、$\forall x \, (\neg (x = 0) \to \exists y \, (x \cdot y = 1))$ と $\forall x \, \forall y \, (x \cdot y = 0 \to (x = 0 \vee y = 0))$ が true であり、$\forall x \, \exists y \, (y \cdot y = x)$ が false であることが確認されます。

無限の構造の場合、条項 6 と 7 は無限に多くの要素に及び、定義にはアルゴリズムが示されていません。これは定義上の欠陥ではありません。第 11 章では、$\mathfrak{N}$ で真となる文の集合は算術公式によっても定義できないことを示しています。

::: check chk:fol-satisfaction
1. $\mathfrak{A}$では、$\exists x \, R(x, x)$と$\forall x \, (\neg (x = c) \to \exists y \, R(y, x))$を決定します。
2. $\mathfrak{G}$では、$\forall x \, \forall y \, (E(x, y) \to \neg E(y, x))$と$\exists x \, \forall y \, \neg E(y, x)$を決定します。
3. $s(x) = 1$ と $s(y) = 0$ を $(\{0, 1, 2, 3\}, <)$ にします。 $\exists y \, (x < y)[s]$ と $(x < y)[s]$ を決定し、$s(y)$ の使用において 2 つの答えが異なる理由を説明してください。
:::
