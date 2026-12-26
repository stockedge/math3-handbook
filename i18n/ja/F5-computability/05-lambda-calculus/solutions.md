---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:lcalc-terms
1. $(\lambda x.\, ((x y)\, (\lambda z.\, (z x))))$、自由変数 $y$ のみ。
2. 最初の 2 つ: どちらも de Bruijn 形式の $\lambda\, \lambda\, 1\, 0$ です。 3番目は$\lambda\, \lambda\, 0\, 1$です。
3. バインドされた $x$ は、最初に $\lambda x'.\, x z x'$ に名前変更する必要があります。
:::

::: answer chk:lcalc-beta
1. $(\lambda x y.\, y x) a (\lambda z.\, z) \to_\beta (\lambda y.\, y a)(\lambda z.\, z) \to_\beta (\lambda z.\, z) a \to_\beta a$、つまり $3$ ステップです。
2. $\lambda x.\, x x$と$x (\lambda y.\, y)\, z$。 3 番目には redex $(\lambda y.\, y) x$ が含まれています。
:::

::: answer chk:lcalc-church-rosser
1. $M^* = (x x)[z/x] = z z$。すべての Redex が一度に契約されると、$6$ の各条件は $z z$ に達します。
2. $a \to b$、$a \to c$、および $c \to d$ を、$b$ と $d$ 正規形で考えます。$a$ には、$b$ と $d$ という 2 つの正規形があります。
:::

::: answer chk:lcalc-numerals
1. $\mathsf{succ}\, c_1 \to_\beta \lambda f x.\, f (c_1 f x) \to_\beta \lambda f x.\, f ((\lambda x'.\, f x') x) \to_\beta \lambda f x.\, f (f x) = c_2$。
2. $\mathsf{iszero}\, c_2 \twoheadrightarrow_\beta (\lambda z.\, \mathsf{false})((\lambda z.\, \mathsf{false})\, \mathsf{true}) \to_\beta \mathsf{false}$、および$\mathsf{if}\, \mathsf{false}\, M N \twoheadrightarrow_\beta N$。
:::

::: answer chk:lcalc-fixed-points
1. $X = \Theta\, (\lambda x.\, x a)$、$\Theta F =_\beta F (\Theta F) =_\beta (\Theta F)\, a$以降。
2. 正規の順序では $\mathsf{Y}\, \mathsf{I} \to_\beta W W \to_\beta \mathsf{I} (W W) \to_\beta W W$、つまりサイクルが与えられるため、@thm:lcalc-standardization によって正規形は存在しません。
:::

::: answer chk:lcalc-equivalence
1. $\lambda x.\, \Omega$: $(\lambda x.\, \Omega)\, c_n$ のすべての縮小はそれ自体または $\Omega$ であり、どちらも正常ではありません。
2. $H$の式の$F = \lambda x.\, x$と$G = \lambda x y z.\, \mathsf{succ}\, z$で加算を定義します。
:::

::: answer chk:lcalc-combinators
1. $[x]\, (y x) = \mathsf{S}\, (\mathsf{K} y)\, (\mathsf{S}\, \mathsf{K}\, \mathsf{K})$、そして $a$ に適用すると、$\mathsf{K} y a\, (\mathsf{S}\, \mathsf{K}\, \mathsf{K}\, a) \to y\, (\mathsf{S}\, \mathsf{K}\, \mathsf{K}\, a) \twoheadrightarrow y a$ になります。同様に、$[x]\, (x y) = \mathsf{S}\, (\mathsf{S}\, \mathsf{K}\, \mathsf{K})\, (\mathsf{K} y)$ は $a y$ を与えます。
2. $\mathsf{K} a c\, (\mathsf{K} b c) \to a\, (\mathsf{K} b c) \to a b$。
:::

## 演習

::: solution exr:lcalc-free
$\{x, y, z\}$: 末尾の $x$ と本体内の $y$ および $z$ は無料です。 α バリアントは $(\lambda u.\, u y)(\lambda v.\, v z)\, x$ です。
:::

::: solution exr:lcalc-first
$(\lambda x y.\, x) a b \to_\beta (\lambda y.\, a) b \to_\beta a$、$2$ステップ。次に、$3$ ステップの $(\lambda y.\, \lambda z.\, z)\, a b \to_\beta (\lambda z.\, z) b \to_\beta b$: $\mathsf{K}\, \mathsf{I}$ は 2 つの引数のうち 2 番目の引数を選択します。
:::

::: solution exr:lcalc-add
用語は、$(\lambda n f x.\, c_2 f (n f x))\, c_3$、次に $\lambda f x.\, c_2 f (c_3 f x)$、$\lambda f x.\, (\lambda y.\, f (f y)) (c_3 f x)$、$\lambda f x.\, f (f (c_3 f x))$、$\lambda f x.\, f (f ((\lambda y.\, f^3 y) x))$、および $c_5$ です。
:::

::: solution exr:lcalc-and
$\mathsf{and} = \lambda p q.\, p q p$、$\mathsf{or} = \lambda p q.\, p p q$、$\mathsf{not} = \lambda p.\, p\, \mathsf{false}\, \mathsf{true}$。たとえば、$\mathsf{and}\, \mathsf{true}\, q \twoheadrightarrow_\beta \mathsf{true}\, q\, \mathsf{true} \twoheadrightarrow_\beta q$ と $\mathsf{and}\, \mathsf{false}\, q \twoheadrightarrow_\beta \mathsf{false}$。他の行も同様です。
:::

::: solution exr:lcalc-strategies
通常の順序では 1 ステップで $z$ が得られます。適用順序は、各ステップで $D D \to_\beta D D D \to_\beta D D D D$ を減らし、さらに $D$ を 1 つ減らし、決して停止しません。
:::

::: solution exr:lcalc-exp-zero
1. $\mathsf{exp}\, c_m c_0 \twoheadrightarrow_\beta c_0 c_m \twoheadrightarrow_\beta \lambda x.\, x$、$c_1$以外の通常形なのでβ等価ではありません。
2. @prop:lcalc-arithmetic による $c_n\, (\mathsf{mult}\, c_m)\, c_1 =_\beta (\mathsf{mult}\, c_m)^n c_1 =_\beta c_{m^n}$、$n = 0$ 用。
:::

::: solution exr:lcalc-ackermann
1. $\mathsf{ack}\, c_0 =_\beta \mathsf{succ}$、および$\mathsf{ack}\, c_{m + 1} =_\beta T\, (\mathsf{ack}\, c_m)$。 $g = \mathsf{ack}\, c_m$、$T g c_n =_\beta g^{n + 1} c_1$付き。つまり、$\mathsf{ack}\, c_{m + 1} c_0 =_\beta g c_1$と$\mathsf{ack}\, c_{m + 1} c_{n + 1} =_\beta g\, (\mathsf{ack}\, c_{m + 1} c_n)$、@def:prec-ackermannの方程式です。 $m$ と内部の $n$ での誘導により、主張が得られます。
2. プリミティブ再帰は数値に対する関数を反復します。ここで、$c_m$ は関数のマップである $T$ を反復します。これはより強力な再帰です。
:::

::: solution exr:lcalc-weak-cr
1. $M \Rightarrow N_1$ と $M \Rightarrow N_2$ なので、@thm:lcalc-church-rosser の証明のステップ 3 で両方とも $M^*$ に到達し、$\Rightarrow$ は $\twoheadrightarrow_\beta$ に含まれます。
2. $b \to a$、$b \to c$、$c \to b$、$c \to d$とします。 1 ステップ リダクトの各ペアは一致しますが、$b$ には正規形 $a$ および $d$ があります。したがって、単一ステップの会合では合流が得られず、@thm:lcalc-church-rosser の証明には並列還元が必要です。
:::

::: solution exr:lcalc-eater
$M = \Theta\, \mathsf{K}$。次に、$M =_\beta \mathsf{K} M$、つまり $M N =_\beta \mathsf{K} M N =_\beta M$ です。 $M =_\beta \lambda y.\, M$も。 $M$ が正規形 $P$ だった場合、$\lambda y.\, P$ も $M$ の正規形になり、@thm:lcalc-unique-normal-form による $P = \lambda y.\, P$ になりますが、これはサイズ的に不可能です。
:::

::: solution exr:lcalc-bracket-beta
まず、$c$ の誘導により $[x]\, c =_\beta \lambda x.\, c$ を表示します。 $\mathsf{S}\, \mathsf{K}\, \mathsf{K} \twoheadrightarrow_\beta \lambda z.\, \mathsf{K} z (\mathsf{K} z) \twoheadrightarrow_\beta \lambda z.\, z$。 $\mathsf{K} c \to_\beta \lambda y.\, c$。$x$ が $c$ にない場合は $\lambda x.\, c$ です。そして$\mathsf{S}\, (\lambda x.\, c)(\lambda x.\, d) \twoheadrightarrow_\beta \lambda z.\, c[z/x]\, d[z/x] = \lambda x.\, c d$。次に、$=_\beta$ はアプリケーションと $\lambda$ によって保存されるため、$M$ で帰納します。
:::

::: solution exr:lcalc-undecidable
@prop:lcalc-recursive-definableと@thm:murec-normal-formの証明はプログラム内で統一されています。したがって、プログラムは各レジスタ プログラム $e$ を、$e$ の関数を λ 定義する閉項 $F_e$ に変換します。次に、$F_e c_x$ は、$e$ が $x$ で停止したときとまったく同じ通常の形式になります。通常形態を決定するプログラムが停止を決定します。
:::

::: solution exr:lcalc-church1941
1. ステップは、$(\lambda x.\, P) Q$ を $P[Q/x]$ に置き換えます。 $x$は$P$、$\operatorname{FV}(P[Q/x]) = (\operatorname{FV}(P) \setminus \{x\}) \cup \operatorname{FV}(Q)$で自由なので、redexの自由変数です。各 $\lambda$ は変数を保持するため、$N$ は λI 項です。
2. $c_1$、$\mathsf{succ}$、$\mathsf{add}$、$\mathsf{mult}$ は λI 項です。 $c_0 = \lambda f x.\, x$ と $\mathsf{K}$ は引数を破棄するため、そうではありません。そのため、チャーチの正の整数は $1$ から始まります。
:::

::: solution exr:lcalc-schonfinkel1924
$\mathsf{B} = \mathsf{S}\, (\mathsf{K}\, \mathsf{S})\, \mathsf{K}$: $\mathsf{B} f g x \to \mathsf{K}\, \mathsf{S} f (\mathsf{K} f)\, g x \to \mathsf{S}\, (\mathsf{K} f)\, g x \twoheadrightarrow f (g x)$。そして、$\mathsf{C} = \mathsf{S}\, (\mathsf{B}\, \mathsf{B}\, \mathsf{S})\, (\mathsf{K}\, \mathsf{K})$: $\mathsf{C} f x \twoheadrightarrow \mathsf{S} f (\mathsf{K} x)$、$\mathsf{S} f (\mathsf{K} x)\, y \to f y (\mathsf{K} x y) \to f y x$。
:::

::: solution exr:lcalc-compute
1. ステップは、$12$、$45$、$248$、$1\,525$、$10\,384$、$78\,831$です。
2. $m = 0, 1, 2, 3$ および $n = 0, \dots, 3$ の場合、手順は $6, 6, 6, 6$ です。 $10, 13, 16, 19$; $17, 33, 55, 83$;および $37, 191, 881, 3\,795$。$\mathsf{ack}\, c_3 c_3$ は $c_{61}$ に達します。
3. $21$ の弱いステップ、$2$ に対する $c_2 f x$ の β ステップ。
:::

::: solution exr:lcalc-lean
```lean
def Church.mul (m n : Church α) : Church α := fun f => m (n f)

example : Church.mul (two : Church α) three = fun f x => f (f (f (f (f (f x))))) := rfl

def Church.ofNat : ℕ → Church α
  | 0 => fun _ x => x
  | n + 1 => fun f x => f (Church.ofNat n f x)

theorem Church.ofNat_apply (n : ℕ) (f : α → α) (x : α) :
    Church.ofNat n f x = f^[n] x := by
  induction n with
  | zero => rfl
  | succ n ih =>
    show f (Church.ofNat n f x) = f^[n + 1] x
    rw [ih, Function.iterate_succ_apply']

theorem Church.ofNat_add (m n : ℕ) :
    Church.add (Church.ofNat m) (Church.ofNat n) = (Church.ofNat (m + n) : Church α) := by
  funext f x
  show Church.ofNat m f (Church.ofNat n f x) = Church.ofNat (m + n) f x
  simp only [Church.ofNat_apply, Function.iterate_add_apply]
```
:::
