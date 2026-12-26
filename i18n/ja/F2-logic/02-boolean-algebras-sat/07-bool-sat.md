---
title: 充足可能性の問題
---

ここで構造から計算に移ります。論理に関する多くの質問が 1 つの質問になります。「与えられた一連の節は満たされるか?」というものです。 $\Gamma \cup \{\neg \varphi\}$ が満たされない場合は、@prop:plf-consequence-unsat、$\Gamma \models \varphi$ となり、式の否定が満たされない場合は、式はトートロジーになります。

::: definition def:bool-sat (充足可能性の問題)
**充足可能性問題** (SAT) は、節の有限集合 $S$ が与えられた場合、$S$ の各節を満たす真理の割り当ては存在するか、という問いを立てます。
:::

::: lean def:bool-sat
:::

真理値表は、命令 $2^n \ell$ の時点で、変数 $n$ と全長 $\ell$ について答えます。 $\ell$ の多項式によって制限される時間内にそれを答えるアルゴリズムは知られていません。このセクションでは、高速アルゴリズムを使用して入力のクラスを扱い、@prop:bool-cnf-blowup を爆発させることなく各式を SAT に削減する方法を説明します。

## ホーンの公式

::: definition def:bool-horn (ホーン式)
**ホーン式**は、各節に最大 1 つの正のリテラルを持つ CNF です。
:::

::: lean def:bool-horn
:::

ホーン節は原則として読みます。句 $\neg p_1 \vee \dots \vee \neg p_k \vee q$ は $p_1 \wedge \dots \wedge p_k \to q$ と同等です。つまり、$p_1, \dots, p_k$ のすべてが成立する場合、$q$ が成立します。 $k = 0$ では、事実 $q$ になります。正のリテラルのない句 $\neg p_1 \vee \dots \vee \neg p_k$ は、$p_1, \dots, p_k$ がすべて成り立つわけではないことを示します。それを目標と呼びます。アルゴリズムは、満足する各代入が true でなければならない変数をマークします。

::: algorithm alg:bool-horn (マーキングアルゴリズム)
1. 各ファクトの変数にマークを付ける
2. 一部のルール $p_1 \wedge \dots \wedge p_k \to q$ には $p_1, \dots, p_k$ がマークされていますが、$q$ にはマークがありません: $q$ をマーク
3. 何らかの目標にそのすべての変数がマークされている場合: "unsatisfiable" を返す
4. それ以外の場合: マークされた変数に 1 を与え、その他の変数に 0 を与える代入を返します。
:::

::: theorem thm:bool-horn-sat (ホーンの満足度)
@alg:bool-horn が正しいです。 $H$ が満たされる場合、返される代入 $v_M$ は $H$ を満たし、$H$ を満たす各代入は、$v_M$ が true にする各変数に 1 を与えます。各節にカウンターを使用すると、アルゴリズムは $H$ の長さで線形に時間内に実行されます。
:::

::: proof
$w$ が $H$ を満たすようにします。マークの順序に沿った帰納法によって、$w$ がマークされた各変数に 1 を与えることを示します。変数 $q$ は、他の変数が以前にマークされていたルールによってマークされます。 $w$ はそれらに 1 を与え、$w$ はルールを満たすため、$w(q) = 1$ になります。したがって、目標のすべての変数がマークされている場合、$w$ はそれを満たさず、$H$ には満足のいく割り当てがありません。

どの目標にもそのすべての変数がマークされていないとします。この場合、ゴールにはマークされていない変数 $p$ があり、$\neg p$ の $v_M$ の下の値は 1 になります。先頭が $q$ のルールは、$q$ がマークされている場合に満たされます。 $q$ がマークされていない場合、一部の $p_i$ はマークされません。そうでない場合は、ステップ 2 で $q$ がマークされるためです。この場合、$\neg p_i$ の値は 1 になります。したがって、$v_M$ は $H$ を満たします。

当面は、変数がマークされていない負のリテラルの数を節ごとに保持し、変数ごとにそれが否定的に出現する節のリストを保持します。変数をマークすると、これらのカウンターが減少し、そのカウンターが 0 に達するとルールが起動されます。各リテラルは 1 回処理されます。
:::

@fig:bool-horn-marking は 5 つの句に対してアルゴリズムを実行します。プログラム example/F2/sat/horn.go は、証明のカウンターを使用してこれを実装します。

::: figure fig:bool-horn-marking {fig=f2-bool-horn-marking width=0.9}
$p$、$p \to q$、$p \wedge q \to r$、$r \wedge s \to t$、およびゴール $\neg t$ を含むホーン式のマーキング アルゴリズム。ステップ 1 では $p$ にマークが付けられ、ステップ 2 では $q$ に続いて $r$ にマークが付けられます。 $s$ はマークされていないため、$t$ のルールは実行されません。目標は満たされており、答えは $p = q = r = 1$、$s = t = 0$ です。
:::

## ツェイティンの変革

式 $\varphi$ が満足できるかどうかを判断するには、それを CNF に入れることができますが、@prop:bool-cnf-blowup までに CNF が指数関数的に長くなる可能性があります。解決策は、同等以下を求めることです。変数ではない$\varphi$の各部分式$\psi$に新たな変数$x_\psi$を与え、変数$p$に$x_p = p$を書き込みます。このような $\psi$ ごとに、その部分の新しい変数に関して $x_\psi \leftrightarrow \psi$ という句を記述します。たとえば、$\psi = \alpha \wedge \beta$ の場合、式 $x_\psi \leftrightarrow (x_\alpha \wedge x_\beta)$ は 3 つの条項に相当します。
$$ \neg x_\psi \vee x_\alpha, \quad \neg x_\psi \vee x_\beta, \quad x_\psi \vee \neg x_\alpha \vee \neg x_\beta. $$
$\varphi$ の **Tseitin 変換** $T(\varphi)$ は、これらすべての句と $x_\varphi$ 句のセットであり、$\varphi$ が true (@fig:bool-tseitin) であることを示します。

::: figure fig:bool-tseitin {fig=f2-bool-tseitin width=0.9}
$(p \wedge q) \vee \neg r$のツェイティン化。ツリーの各内部ノードは、ルートの $x_1$、$p \wedge q$ の $x_2$、および $\neg r$ の $x_3$ という新しい変数を取得します。各ノードの横にある句は、その変数がノードの値を持つことを示しています。ユニット句 $x_1$ は、ルートが true であることを要求します。全部で9条あります。
:::

::: algorithm alg:bool-tseitin (ツェイチン変換)
1. $\varphi$ の形成ツリーを葉から上に向かって歩きます
2. |変数 $p$: そのリテラルは $p$ です
3. |リテラル $a$ (および $b$) の一部を持つノード $\psi$: 新しい変数 $x$ を取得し、$a$ と $b$ に $x \leftrightarrow \psi$ の句を追加します。 $\psi$ のリテラルは $x$ です
4. ルートのリテラルからなるunit句を追加します。
:::

以下は、ノードのリテラルを返す、examples/F2/sat の関数 `tseitin` の本体です。リテラルは整数で、`-x` は $\neg x$ です。

```go file=examples/F2/sat/tseitin.go region=tseitin
if f.Kind == formula.Var {
    return vs.Lit(f.Name, false)
}
x := vs.Fresh()
add := func(cs ...Clause) { *out = append(*out, cs...) }
switch f.Kind {
case formula.Bot: // x ↔ ⊥
    add(Clause{-x})
    return x
case formula.Not: // x ↔ ¬a
    a := tseitin(f.A, vs, out)
    add(Clause{-x, -a}, Clause{x, a})
    return x
}
a, b := tseitin(f.A, vs, out), tseitin(f.B, vs, out)
switch f.Kind {
case formula.And: // x ↔ (a ∧ b)
    add(Clause{-x, a}, Clause{-x, b}, Clause{x, -a, -b})
case formula.Or: // x ↔ (a ∨ b)
    add(Clause{-x, a, b}, Clause{x, -a}, Clause{x, -b})
case formula.Imp: // x ↔ (a → b)
    add(Clause{-x, -a, b}, Clause{x, a}, Clause{x, -b})
case formula.Iff: // x ↔ (a ↔ b)
    add(Clause{-x, -a, b}, Clause{-x, a, -b}, Clause{x, a, b}, Clause{x, -a, -b})
}
return x
```

::: proposition prop:bool-tseitin (ツェイチン変換)
$\varphi$ の形成ツリーに $m$ ノードがあるものとします。この場合、$T(\varphi)$ には、それぞれ最大 3 つのリテラルからなる最大 $4m + 1$ 節があり、$\varphi$ の場合に正確に満たされます。より正確には、$\varphi$ を満たす各割り当ては、$T(\varphi)$ を満たす割り当てまで一方向に拡張され、$T(\varphi)$ を満たす各割り当ては、$\varphi$ を満たすことになります。
:::

証明は@exr:bool-tseitinです。 $T(\varphi)$ はより多くの変数があるため、$\varphi$ と同等ではありませんが、$\varphi$ の場合は正確に満たされ、SAT が必要とするのはそれだけです。したがって、CNF の SAT は、線形コストに至るまで、すべての配合の充足可能性と同じくらい困難です。同じ考え方で、各文節は 3 つのリテラルの文節に分割できるため、最大 3 つのリテラルの文節に対する SAT (3-SAT) は SAT と同じくらい難しいです。最大 2 つのリテラルの句には、線形アルゴリズム (@exr:bool-2sat) があります。

## クックの定理

1971 年に S. Cook は、SAT が幅広いクラスの [@cook1971] の各問題と同じくらい難しいことを証明しました。提案された答え (満足のいく割り当てなど) を多項式時間でチェックできる場合、問題はクラス NP にあります。 Cook は、NP の各問題が SAT に帰着することを示しました。多項式時間で実行されるプログラムは、問題の各入力を、答えが「はい」の場合に正確に充足可能な CNF に変換します。したがって、SAT の多項式アルゴリズムでは、NP の問題ごとに 1 つが与えられます。そのようなアルゴリズムは知られておらず、アルゴリズムが存在するかどうかは P 対 NP 問題です。 F5 はマシンと時間を定義し、クックの定理を証明します。

::: check chk:bool-sat
1. どの節がホルンですか: $\neg p \vee q$、$p \vee q$、$\neg p \vee \neg q$、$r$?
2. $p$、$p \to q$、$q \wedge r \to s$、$\neg p \vee \neg q$ でマーキング アルゴリズムを実行します。
3. $x \leftrightarrow (a \vee b)$の条項を書きます。
:::
